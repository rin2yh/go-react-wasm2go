package p284

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p283"
	"math"
	"unsafe"
)

func Fn71(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, p, j, c, I, J, q, K, L, h, N, O, P int32
	var Q int32
	var d, k, r, R, S, T, s, U, V, W, t, X, Y, i, u, v int64
	var w, x, Z, l, y, z, A, B, aa, n, C, D, E, ab, o, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var e, ao, ap, aq, ar, f, g float64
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
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	p = 4
	Fn9120(m, b+272, p)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = j + base.I32_trunc_sat_f64_u(ao)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(k)
	J = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(J)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681673232070213632
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if q != 0 {
		goto i
	}
	K = Fn10115(m, 181776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(K)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	Fn9394(m, b+224, b+136, 2168016, b+120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	h = j + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ap = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ap
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn10157(m, b+224, b+104, 100944, 2776992)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aq
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 162888, 2777064)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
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
	w = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	l = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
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
	A = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	n = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	C = k + -1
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
	D = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	o = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto j
b:
	l = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
k:
	if base.F64_ge(f, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	aa = Fn9997(m, g)
	a = m.M
	n = aa
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	o = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	ab = Fn9997(m, e)
	a = m.M
	o = ab
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto u
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, c, n, J, K, L, N, o, e, O, f, i, P int32
	var p, q, r, Q, s, g, R, h, j, S, t, u, v, T, U, V int32
	var W, k, X int32
	var d, w, Y, Z, aa, x, y, ab, ac, ad, ae, l, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, z, A, as, at, au, av, B int64
	var aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, C, D, aF, aG, aH, aI, E, F float64
	G = m.G0
	b = G - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	n = c + l1
	aE = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aE
	w = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Fn10157(m, b+384, b+224, 376, 3223032)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn8763(m, b+288, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	y = 4688572117778694144
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn9218(m, b+368, b+192, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	if 1 < uint64(l+-1) {
		goto h
	}
	C = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto d
	}
b:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2464
		return
	}
a:
	return
d:
	o = 0
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ai == 7 {
		goto i
	}
	e = o
j:
	if e == 0 {
		f = o
		goto k
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = O
k:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[3])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + P
	q = i & 65535
	r = q << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	aG = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aG
l:
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	s = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto m
	}
	g = s
n:
	if g == 0 {
		h = s
		goto o
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = R
o:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + S
	u = j & 65535
	v = u << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aI = *(*float64)(unsafe.Add(a, uint32(t+v+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aI
p:
	z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn10157(m, b+304, b+96, 128016, 3223248)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn9886(m, b+240, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(B+-1) {
		goto q
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+240))
	F = float64(0)
	k = base.F64_gt(E, F) | base.F64_lt(E, F) ^ 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(k)
	goto b
h:
	if l == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	N = Fn10003(m, b+144)
	a = m.M
	if N == 0 {
		goto b
	}
	goto d
i:
	e = base.I32_trunc_sat_f64_u(aF)
	goto j
e:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	Fn9162(m, b+256, b+128, 262272, 3223104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(aH)
	goto n
f:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn9162(m, b+256, b+112, 245536, 3223176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
q:
	if base.B2i32(B == 0) != 0 {
		k = 1
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	W = Fn10003(m, b+48)
	a = m.M
	k = base.B2i32(W == 0)
	goto g
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, i, d, f, g, B, n, C, D, E, F, j, G int32
	var H, I, J, K, L, N, e, o, p, O, P, Q, R, S int32
	var c, T, U, q, V, W, X, r, s, Y, Z, aa, ab, ac, ad, ae int64
	var af, t, ag, ah, ai, aj, ak, u, al, am, an, v, h, ao, w, ap int64
	var aq, k, ar, as, at, l, au, x int64
	var av, aw, ax, ay, az float64
	y = m.G0
	b = y - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	i = 2
	d = Fn10114(m, l1, i)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	Fn9120(m, b+368, i)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = f + base.I32_trunc_sat_f64_u(av)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if n != 0 {
		goto d
	}
	C = Fn10115(m, 463080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(C)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Fn9394(m, b+272, b+224, 2277960, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn9304(m, b+272, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn10113(m, j+3669, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == F {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9166(m, b+384, b+144, 216944, b+128, 4165368, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn10113(m, j+3670, d)
	a = m.M
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn9166(m, b+272, b+112, 216960, b+96, 4165512, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	L = Fn10113(m, j+3666, d)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn9166(m, b+272, b+80, 455040, b+64, 4167024, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	e = f + d
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(o)
	p = f + o
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+576)))
	aw = *(*float64)(unsafe.Add(a, uint32(p)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aw
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn9881(m, b+304, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if w == 0 {
		goto c
	}
	if w != 7 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto c
	}
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn10157(m, b+272, b+16, 216944, 4167096)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ay
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	as = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10157(m, b+272, b, 216960, 4167168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	az = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = az
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2448
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, l, F, G, H, I, h, J, K, L, N, n int32
	var f, O, g, i, P, o, p, q, Q, R int32
	var c, r, S, T, U, V, W, X, Y, Z, aa, s, ab, ac, t, u int64
	var ad, ae, af, ag, v, w, ah, ai, x, d, y, z, aj, ak, al, am int64
	var an, ao, ap, aq, j, k, ar, as, at, au int64
	var av, A, B, aw, ax, ay float64
	C = m.G0
	b = C - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = e + l1
	av = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	Fn9881(m, b+512, b+304, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn10157(m, b+496, b+272, 427520, 4326648)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(s+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+432))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
e:
	n = 0
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if an == 7 {
		goto i
	}
	f = n
j:
	if f == 0 {
		g = n
		goto k
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = O
k:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[7])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	o = e + P
	p = i & 65535
	q = p << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ay = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ay
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 2592
		return
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 6 {
		goto b
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aw) == 0) != 0 {
		goto b
	}
	if h|128 == 195 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	Fn9293(m, b+480, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
l:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	w = 4691998058571890688
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn9233(m, b+464, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	z = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9118(m, b+384, b+128, b+112, b+96, b+80)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn10015(m, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if s == 0 {
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	I = Fn10003(m, b+208)
	a = m.M
	if I == 0 {
		goto e
	}
	goto d
b:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	goto l
i:
	f = base.I32_trunc_sat_f64_u(ax)
	goto j
f:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn9162(m, b+320, b+48, 480504, 4326720)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, ac, ad, c, d, e, f, ae, af, ag, ah, g, h int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, i, j, as, at, au, av int64
	var aw, ax, ay, az, k, l, n, o, aA, aB, p int64
	q = m.G0
	b = q - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	Fn10157(m, b+448, b+368, 443768, 3932088)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	Fn10157(m, b+432, b+352, 111736, 3932160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	Fn9870(m, b+416, b+336, b+320, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	Fn10157(m, b+464, b+288, 444040, 3932232)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	Fn9881(m, b+416, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn10157(m, b+416, b+240, 241168, 3932304)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	e = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn9870(m, b+416, b+224, b+208, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn10157(m, b+416, b+176, 444040, 3932376)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn9881(m, b+416, b+160, b+144)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	Fn10157(m, b+416, b+128, 443768, 3932448)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn10157(m, b+416, b+112, 127168, 3932520)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn9870(m, b+416, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn10157(m, b+416, b+48, 241168, 3932592)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	n = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn9870(m, b+416, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2528
		return
	}
a:
	return
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, b, ai, aj, ak, u, v, w, al, x, y, z, am, an, ao, A int32
	var ap, aq, B, C, D, E, F, ar, as, G, H, I, J int32
	var c, j, K, L, at, au, av, aw, N, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, O, P, aF, aG, Q, aH, aI, l, R, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU int64
	var e, S, n, T, f, U, o, V, W, p, X, aV, Y, g, Z, q float64
	var aa, h, ab, r, ac, aW, d, ad, s, ae, i, af, t, ag float64
	ah = m.G0
	b = ah - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ai-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	K = j & 4294967295
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(L) == 4 {
		goto c
	}
	if K == 4 {
		goto c
	}
	if L == 1 {
		u = l1
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn9067(m, b+272, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = b + 272
d:
	e = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
f:
	if j == 1 {
		x = l2
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	Fn9067(m, b+224, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = b + 224
g:
	f = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
i:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	W = base.F64_convert_i32_u(int32(uint32(w) >> (uint(z) % 32)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = W
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	Q = N
	X = W
j:
	if j == 1 {
		A = l2
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	Fn9067(m, b+224, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = b + 224
k:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	aV = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_sub(float64(32), aV)
	l = Q
	Y = X
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if base.I32_wrap_i64(R) != 4 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	Fn9070(m, b+240, 9, b+64, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	if base.I32_wrap_i64(l) != 4 {
		goto o
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9070(m, l0, 7, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
p:
	m.G0 = b + 2352
	return
a:
	return
c:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn9070(m, b+272, 11, b+160, b+144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	p = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	if K != 4 {
		Q = k
		X = p
		goto j
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn9070(m, b+256, 1, b+112, b+96)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = k
	Y = p
	goto l
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		v = 0
		goto q
	}
	S = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), S)), e)
	if base.F64_lt(n, float64(0)) != 0 {
		goto r
	}
	T = n
s:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
q:
	w = v
	goto f
r:
	T = base.F64_add(n, S)
	goto s
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		y = 0
		goto t
	}
	U = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), U)), f)
	if base.F64_lt(o, float64(0)) != 0 {
		goto u
	}
	V = o
v:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
t:
	z = y
	goto i
u:
	V = base.F64_add(o, U)
	goto v
m:
	if R == 1 {
		B = b + 272
		goto w
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	Fn9067(m, b+224, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = b + 224
w:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto x
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
y:
	h = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
A:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_s(D << (uint(F) % 32))
	goto n
x:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto B
	}
	Z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Z)), g)
	if base.F64_lt(q, float64(0)) != 0 {
		goto C
	}
	aa = q
D:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
B:
	D = C
	goto y
C:
	aa = base.F64_add(q, Z)
	goto D
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		E = 0
		goto E
	}
	ab = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ab)), h)
	if base.F64_lt(r, float64(0)) != 0 {
		goto F
	}
	ac = r
G:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
E:
	F = E
	goto A
F:
	ac = base.F64_add(r, ab)
	goto G
o:
	if l == 1 {
		d = Y
		goto H
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn9067(m, b+224, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+224))
	d = aW
H:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
J:
	i = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(J | H)
	goto p
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		G = 0
		goto M
	}
	ad = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ad)), d)
	if base.F64_lt(s, float64(0)) != 0 {
		goto N
	}
	ae = s
O:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
M:
	H = G
	goto J
N:
	ae = base.F64_add(s, ad)
	goto O
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto P
	}
	af = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), af)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto Q
	}
	ag = t
R:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
P:
	J = I
	goto L
Q:
	ag = base.F64_add(t, af)
	goto R
}
func Fn1290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, k, c, e, H, f, i, I, l, n, o, J, K int32
	var L, p, g, N, h, j, O, q, r, s, P, Q, R, S, T, U int32
	var V int32
	var d, W, X, Y, Z, t, u, aa, ab, ac, ad, v, ae, af, w, ag int64
	var ah, ai, aj, x, y, z, A, ak, al, am, an, B, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, C, D, aG, aH, aI float64
	E = m.G0
	b = E - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W == 7 {
		goto i
	}
	e = k
j:
	if e == 0 {
		f = k
		goto k
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = H
k:
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[8])))
	if int32(uint32(i)>>16) != f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + I
	n = i & 65535
	o = n << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	aF = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aF
l:
	t = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	Fn9870(m, b+320, b+256, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(v+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
e:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2464
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(aE)
	goto j
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn9162(m, b+336, b+272, 267904, 3080544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	Fn10155(m, b+384, b+192, 245448, 3080616, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	Fn10155(m, b+368, b+176, 245536, 3080688, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn10157(m, b+352, b+160, 262944, 3080760)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn9876(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	Fn10015(m, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w == 0 {
		goto n
	}
	if w != 7 {
		goto f
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto f
	}
n:
	p = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == 7 {
		goto o
	}
	g = p
p:
	if g == 0 {
		h = p
		goto q
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = N
q:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + O
	r = j & 65535
	s = r << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ah
	aI = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aI
h:
	x = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9876(m, b+336, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
m:
	if v == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	L = Fn10003(m, b+208)
	a = m.M
	if L != 0 {
		goto e
	}
	goto b
o:
	g = base.I32_trunc_sat_f64_u(aH)
	goto p
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn9162(m, b+336, b+64, 227976, 3080832)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, k, d, J, p, K, q, L, N, h, O, P, Q int32
	var R int32
	var e, r, i, s, S, T, U, t, V, W, X, u, Y, Z, j, v int64
	var w, x, y, aa, l, z, A, B, C, ab, n, D, E, F, ac, o int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, c, ar, as, at, f, g float64
	G = m.G0
	b = G - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+272, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = k + base.I32_trunc_sat_f64_u(aq)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(J)
	p = base.I32_wrap_i64(r)
	if p != 0 {
		goto i
	}
	i = 7
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(i)
	if p != 0 {
		goto k
	}
	c = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681529745802788864
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	if q != 0 {
		goto m
	}
	L = Fn10115(m, 179496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn9394(m, b+224, b+136, 2165568, b+120)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
n:
	h = k + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn10157(m, b+224, b+104, 98856, 2766264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = as
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	at = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn10157(m, b+224, b+88, 132312, 2766336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	x = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(x) {
		goto p
	}
	y = x
q:
	l = y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	B = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(B) {
		goto s
	}
	C = B
t:
	n = C
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674222376
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	D = i + -1
	if 3 < uint64(D) {
		goto d
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto v
	}
	F = E
w:
	o = F
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto x
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	Fn10004(m, l0, b+24, b+8)
	a = m.M
y:
	m.G0 = b + 2352
	return
a:
	return
i:
	i = r
	goto j
k:
	c = ap
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto n
b:
	l = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
z:
	aa = Fn9997(m, f)
	a = m.M
	l = aa
	goto f
p:
	y = 9221120237041090560
	goto q
c:
	n = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
A:
	ab = Fn9997(m, g)
	a = m.M
	n = ab
	goto g
s:
	C = 9221120237041090560
	goto t
d:
	o = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
B:
	ac = Fn9997(m, c)
	a = m.M
	o = ac
	goto h
v:
	F = 9221120237041090560
	goto w
x:
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto y
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, e, x, y, z, A int32
	var B, C, D int32
	var c, d, E, F, G, H, I, J, K, L, N, f, g, O, P, Q int64
	var R, h, S, i, j, T, U, V, W, X, Y, Z, aa, k, l, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC float64
	n = m.G0
	b = n - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(o-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d == c {
		goto c
	}
	if d != 7 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto c
	}
g:
	if base.I32_wrap_i64(d) != 81 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	Fn9177(m, l0, b+288)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
i:
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	Fn10157(m, b+448, b+272, 177440, 3750216)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn10157(m, b+2512, b+256, 125312, 3750288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 0
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g
	if f != g {
		goto j
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_gt(az, float64(0)) != 0 {
		goto d
	}
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
e:
	m.G0 = b + 2528
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	Fn10157(m, l0, b+304, 436512, 3750144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
d:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	e = w + l1
	aA = *(*float64)(unsafe.Add(a, uint32(e)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aA
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	Fn10157(m, b+400, b+208, 436112, 3750360)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if I != 81 {
		goto l
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn9108(m, b+384, b+112, b+96, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
m:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn9870(m, b+368, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if an != 1 {
		goto f
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if ao != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	aB = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aB, aC)
	goto e
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	u = Fn10149(m, b+240, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 1 {
		goto k
	}
	goto d
l:
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn10157(m, b+352, b+192, 904696, 6215568)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn9876(m, b+384, b+176, b+160, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9558(m, b+2512, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, k, d, J, p, K, q, L, N, h, O, P, Q int32
	var R int32
	var e, r, i, s, S, T, U, t, V, W, X, u, Y, Z, j, v int64
	var w, x, y, aa, l, z, A, B, C, ab, n, D, E, F, ac, o int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, c, ar, as, at, f, g float64
	G = m.G0
	b = G - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+272, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = k + base.I32_trunc_sat_f64_u(aq)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(J)
	p = base.I32_wrap_i64(r)
	if p != 0 {
		goto i
	}
	i = 7
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(i)
	if p != 0 {
		goto k
	}
	c = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681566029686505472
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if q != 0 {
		goto m
	}
	L = Fn10115(m, 180496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn9394(m, b+224, b+136, 2166504, b+120)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
n:
	h = k + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn10157(m, b+224, b+104, 99384, 2771592)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = as
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	at = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn10157(m, b+224, b+88, 132312, 2771664)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	x = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(x) {
		goto p
	}
	y = x
q:
	l = y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	B = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(B) {
		goto s
	}
	C = B
t:
	n = C
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674222376
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	D = i + -1
	if 3 < uint64(D) {
		goto d
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto v
	}
	F = E
w:
	o = F
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto x
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	Fn10004(m, l0, b+24, b+8)
	a = m.M
y:
	m.G0 = b + 2352
	return
a:
	return
i:
	i = r
	goto j
k:
	c = ap
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto n
b:
	l = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
z:
	aa = Fn9997(m, f)
	a = m.M
	l = aa
	goto f
p:
	y = 9221120237041090560
	goto q
c:
	n = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
A:
	ab = Fn9997(m, g)
	a = m.M
	n = ab
	goto g
s:
	C = 9221120237041090560
	goto t
d:
	o = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
B:
	ac = Fn9997(m, c)
	a = m.M
	o = ac
	goto h
v:
	F = 9221120237041090560
	goto w
x:
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto y
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, c, j, J, K, L, N, k, d, O, e, h, P int32
	var l, n, o, Q, R, S, p, f, T, g, i, U, q, r, s, V int32
	var W, X int32
	var t, Y, Z, aa, u, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, w, ap, aq, ar, as, x, y, z, at, au, av, aw int64
	var ax, ay, A, B, az, aA, C, D, aB, aC, aD, aE int64
	var aF, aG, aH, aI, E, F, aJ, aK float64
	G = m.G0
	b = G - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	aF = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Fn10157(m, b+352, b+272, 376, 3201000)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	Fn8763(m, b+320, b+256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	v = 4688560160589742080
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	Fn9218(m, b+336, b+240, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn9933(m, l0, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if w == 0 {
		goto b
	}
	if w != 7 {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto b
	}
h:
	k = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ap == 7 {
		goto i
	}
	d = k
j:
	if d == 0 {
		e = k
		goto k
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = O
k:
	if e == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(h)>>16) != e {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + P
	n = h & 65535
	o = n << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	aI = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aI
l:
	x = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn10157(m, b+368, b+96, 263368, 3201144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(z+-1) {
		goto m
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+368))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto c
	}
b:
	m.G0 = b + 2448
	return
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(aH)
	goto j
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	Fn9162(m, b+288, b+112, 245536, 3201072)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
c:
	p = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto n
	}
	f = p
o:
	if f == 0 {
		g = p
		goto p
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = T
p:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[13])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + U
	r = i & 65535
	s = r << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	aK = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aK
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn10157(m, b+288, b+48, 130952, 3201288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	if z == 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	S = Fn10003(m, b+80)
	a = m.M
	if S != 0 {
		goto b
	}
	goto c
n:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto o
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn9162(m, b+288, b+64, 269504, 3201216)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, k, d, J, p, K, q, L, N, h, O, P, Q int32
	var R int32
	var e, r, i, s, S, T, U, t, V, W, X, u, Y, Z, j, v int64
	var w, x, y, aa, l, z, A, B, C, ab, n, D, E, F, ac, o int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, c, ar, as, at, f, g float64
	G = m.G0
	b = G - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+272, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = k + base.I32_trunc_sat_f64_u(aq)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(J)
	p = base.I32_wrap_i64(r)
	if p != 0 {
		goto i
	}
	i = 7
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(i)
	if p != 0 {
		goto k
	}
	c = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681567678953947136
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if q != 0 {
		goto m
	}
	L = Fn10115(m, 188416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn9394(m, b+224, b+136, 2174928, b+120)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
n:
	h = k + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ar = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ar
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn10157(m, b+224, b+104, 99408, 2804712)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = as
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	at = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn10157(m, b+224, b+88, 141216, 2804784)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	f = *(*float64)(unsafe.Add(a, uint32(b)+224))
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	x = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(x) {
		goto p
	}
	y = x
q:
	l = y
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	g = *(*float64)(unsafe.Add(a, uint32(b)+288))
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	A = z + -1
	if 3 < uint64(A) {
		goto c
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	B = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(B) {
		goto s
	}
	C = B
t:
	n = C
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	D = i + -1
	if 3 < uint64(D) {
		goto d
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	E = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(E) {
		goto v
	}
	F = E
w:
	o = F
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto x
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	Fn10004(m, l0, b+24, b+8)
	a = m.M
y:
	m.G0 = b + 2352
	return
a:
	return
i:
	i = r
	goto j
k:
	c = ap
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto n
b:
	l = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
o:
	if base.F64_ge(f, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
z:
	aa = Fn9997(m, f)
	a = m.M
	l = aa
	goto f
p:
	y = 9221120237041090560
	goto q
c:
	n = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
A:
	ab = Fn9997(m, g)
	a = m.M
	n = ab
	goto g
s:
	C = 9221120237041090560
	goto t
d:
	o = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto h
u:
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto d
	}
B:
	ac = Fn9997(m, c)
	a = m.M
	o = ac
	goto h
v:
	F = 9221120237041090560
	goto w
x:
	an = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto y
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4689017694865850368
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2481936, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5493696)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2521(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, z, d, c, h, aa, i, t, ab, A, B, C, ac int32
	var ad, ae, af, D, E, u, j, ag, ah, ai, aj, e, F, ak, k, al int32
	var am, G, H, v, l, an, ao, ap, aq, f, I, ar, n, w, J, as int32
	var o, p, K, at, au, av, L, N, x, q, aw, ax, ay, az, g, O int32
	var aA, r, aB int32
	var s, P, aC, aD, aE, aF, Q, aG, aH, aI, aJ, R, aK, S, aL, aM int64
	var aN, aO, aP, aQ, aR, T, aS, y, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, U, a3, V, a4, a5, a6, a7, a8, a9, ba int64
	var W, bb, bc, bd, be, bf, bg float64
	X = m.G0
	b = X - 2480
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(Y-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	z = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	W = *(*float64)(unsafe.Add(a, uint32(c)+24))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = W
	if P == 7 {
		goto e
	}
	h = z
f:
	if h == 0 {
		i = z
		goto g
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aa
g:
	if i == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(t)>>16) != i {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	A = d + ab
	B = t & 65535
	C = B << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	bb = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bb
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	if base.I32_wrap_i64(Q) != 72 {
		goto i
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ad = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bc))+12))
	if ad == 0 {
		goto j
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn10157(m, b+384, b+160, 111680, 4346016)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[21]))))
	u = D * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if uint32(ag) <= uint32(j) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = j + E
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	ai = 72
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(j)>>4)))) = uint8(ai)
	e = j
l:
	F = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	k = ak + e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn10109(m, e, 0, b+144)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = bd
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	Fn10109(m, e, 1, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(e)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	Fn9870(m, b+2464, b+112, b+96, b+80)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 2480
	return
a:
	return
e:
	h = base.I32_trunc_sat_f64_u(W)
	goto f
c:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn9162(m, b+352, b+272, 486384, 4345944)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	Fn10157(m, b+2464, b+256, 111680, 6244728)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	bf = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bf
	av = 2
	L = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[21]))))
	x = L * 12
	q = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	aw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	if uint32(aw) <= uint32(q) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = q + N
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	ay = 72
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(q)>>4)))) = uint8(ay)
	g = q
n:
	O = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aA + g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	Fn10109(m, g, 0, b+240)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bg
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a3
	Fn10109(m, g, 1, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(g)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn9870(m, b+352, b+208, b+192, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
j:
	am = 2
	G = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[21]))))
	v = G * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	an = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if uint32(an) <= uint32(l) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = l + H
	ao = *(*int32)(unsafe.Add(a, _consts[24]))
	ap = 72
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(l)>>4)))) = uint8(ap)
	f = l
p:
	I = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	n = ar + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	w = 0
	Fn10109(m, f, w, b+64)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = be
	T = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	J = 1
	Fn10109(m, f, J, b+48)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(f)
	as = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	o = Fn10049(m, as, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	K = 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + K
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn10109(m, o, w, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn9301(m, b+2464, b+K, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
k:
	aj = Fn10019(m, E, 72)
	a = m.M
	e = aj
	goto l
o:
	aq = Fn10019(m, H, 72)
	a = m.M
	f = aq
	goto p
m:
	az = Fn10019(m, N, 72)
	a = m.M
	g = az
	goto n
}
func Fn2584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694477526012002304
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 725312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2481720, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5493408)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, o, l, f, h, N, d, p, O, P, Q, R, S int32
	var T, U, V, W, q, g, i, X, e, r, Y, Z, aa, ab, ac, ad int32
	var j, ae, af, ag, ah, ai int32
	var c, s, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int64
	var u, v, aw, ax, ay, az, aA, aB, w, aC, aD, aE, aF, aG, x, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, y, z, A, B, aR, n, C int64
	var D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, E, F, a4, a5, G, H, k, a6, I float64
	J = m.G0
	b = J - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	l = o + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	f = b + 400
	h = b + 336
	N = m.G0
	d = N - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto l
	}
	if p != 33 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	Fn8721(m, d+32, d+16)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = an
	Fn8779(m, f, d)
	a = m.M
c:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(t+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(a3))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+496, 4)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn10157(m, b+480, b+304, 376, 5476632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9306(m, b+464, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	u = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn9895(m, b+528, b+256, b+240, b+224, 0, b+392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+512, b+208, 639584, 5476704)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	q = o + W
	a4 = *(*float64)(unsafe.Add(a, uint32(q)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	g = b + 376
	i = b + 192
	X = m.G0
	e = X - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto o
	}
	if r != 33 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE
	Fn8721(m, e+32, e+16)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	Fn8779(m, g, e)
	a = m.M
f:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if 1 < uint64(x+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+376))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if t == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	R = Fn10003(m, b+320)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(a5))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn9120(m, b+448, 2)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn10157(m, b+432, b+160, 376, 5476776)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn9306(m, b+360, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	j = b + 112
	y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto i
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto r
	}
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	n = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9895(m, b+416, b+96, b+80, b+64, 1, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn9870(m, b+360, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10015(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if x == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	ab = Fn10003(m, b+176)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto g
k:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto j
i:
	a6 = *(*float64)(unsafe.Add(a, uint32(j)))
	I = a6
	goto k
r:
	k = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ge(k, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		I = k
		goto k
	}
u:
	aR = Fn9997(m, k)
	a = m.M
	n = aR
	goto j
s:
	B = 9221120237041090560
	goto t
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, F, G, H, I, d, J int32
	var K, L, N, O, P int32
	var c, e, f, Q, R, g, S, T, h, i, j, U, V, W, k, X int64
	var Y, Z, aa, l, n, o, ab, ac, ad, ae, af, p, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var q, r, s, t, u, ay, az, aA, v, aB float64
	w = m.G0
	b = w - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(x-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	e = 4683509416488599552
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	Fn9903(m, b+336, b+240, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(g+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+336))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto b
	}
h:
	s = float64(1)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = s
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	i = 4664559333583880192
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9913(m, b+304, b+192, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(k+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+304))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aB))))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(L)
l:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
m:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn9874(m, b+272, b+64, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2448
	return
a:
	return
b:
	s = float64(0)
	goto i
g:
	if g == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	A = Fn10003(m, b+208)
	a = m.M
	if A != 0 {
		goto h
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(ay))))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(F)
	d = b + 352
f:
	aA = *(*float64)(unsafe.Add(a, uint32(d)))
	p = 1
	v = base.F64_add(aA, float64(-1))
q:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = v
	goto m
j:
	if k == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	C = Fn10003(m, b+160)
	a = m.M
	if C == 0 {
		goto e
	}
	goto d
p:
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn9872(m, b+352, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if base.I32_wrap_i64(l) != 4 {
		goto r
	}
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn9070(m, b+272, 1, b+112, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	az = *(*float64)(unsafe.Add(a, uint32(b)+272))
	p = ad
	v = az
	goto q
r:
	if l == 1 {
		d = b + 352
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn9067(m, b+272, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = b + 272
	goto f
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn9872(m, b+352, b+80)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
n:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto o
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var w, a, x, y, z, A, B, c, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q int32
	var e, R, S, T, U, g, h, i, V, W, X, Y, Z, j, aa, k int64
	var ab, ac, ad, ae, f, af, ag, ah, l, n, d, o, ai, aj, ak, al int64
	var am, an, ao, ap, p, aq, q, r, ar, as, s int64
	var t, at, au, u, v, av, aw float64
	w = m.G0
	a = w - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(x-(a+448)) < 131073 {
		goto d
	}
	Fn8678(m, a+448)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = S
	Fn10157(m, a+416, a+256, 721928, 5546040)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = U
	Fn10157(m, a+400, a+240, 723760, 5546112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = g
	t = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = t
	h = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 37
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	c = B + l1
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	at = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	V = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	Fn10157(m, a+368, a+224, 444352, 5546184)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(a)+424))
	if D == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	Fn9166(m, a+320, a+208, 444352, a+192, 5546256, 1)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = t
	j = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	au = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aa
	Fn10157(m, a+384, a+176, 137896, 5546328)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if 1 < uint64(k+-1) {
		goto g
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+384))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto b
	}
c:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
	m.G0 = a + 2496
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	Fn10157(m, a+320, a+144, 750152, 5546400)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	af = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = af
	if f == 0 {
		goto i
	}
	if f != 7 {
		goto e
	}
	av = *(*float64)(unsafe.Add(b, uint32(a)+368))
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto e
	}
i:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ah
	l = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	Fn8869(m, a+336, a+128, a+112, a+96)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(a)+360))
	if J == 0 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = al
	Fn9166(m, a+320, a+80, 750152, a+64, 5546472, 1)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	am = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = an
	Fn10157(m, a+320, a+48, 750152, 5546544)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ap
	aw = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = aw
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	aq = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	Fn10157(m, a+320, a+32, 137896, 5546616)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = r
	ar = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = as
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9887(m, a+320, a+16, a)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
g:
	if k == 0 {
		goto c
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ac
	G = Fn10003(m, a+160)
	b = m.M
	if G == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var e, I, J, K, L int32
	var c, N, O, P, Q, R, S, i, T, U, V, W, X, Y, f, Z int64
	var aa, j, k, ab, ac, ad, ae, l, n, af, ag, g, ah, ai, aj, ak int64
	var al, d, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var o, p, h, q, r, s, ay, az float64
	_, _ = G, J
	t = m.G0
	b = t - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+464)) < 131073 {
		goto f
	}
	Fn8678(m, b+464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	Fn10157(m, b+448, b+288, 106240, 4605720)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn9881(m, b+368, b+272, b+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(i+-1) {
		goto h
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+368))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
i:
	m.G0 = b + 2528
	return
a:
	return
c:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	k = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn9900(m, b+416, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	Fn10157(m, b+2512, b+144, 101728, 4605936)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	af = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9881(m, b+2512, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	if 1 < uint64(g+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto i
g:
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	Fn10157(m, b+432, b+224, 214592, 4605792)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn10157(m, b+2512, b+208, 130528, 4605864)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = h
	if 1 < uint64(f+-1) {
		goto k
	}
	q = float64(0)
	if base.F64_gt(h, q)|base.F64_lt(h, q) == 1 {
		goto b
	}
	goto c
h:
	if i == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	y = Fn10003(m, b+240)
	a = m.M
	if y == 0 {
		goto b
	}
	goto g
k:
	if f == 0 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	B = Fn10003(m, b+192)
	a = m.M
	if B == 0 {
		goto c
	}
	goto b
d:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	e = H + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	ay = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ay
	al = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	az = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = az
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn10113(m, I+7504, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn3157(m, b+336, b+80, K, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	goto e
j:
	if g == 0 {
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	F = Fn10003(m, b+96)
	a = m.M
	if F == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, o, l, f, h, N, d, p, O, P, Q, R, S int32
	var T, U, V, W, q, g, i, X, e, r, Y, Z, aa, ab, ac, ad int32
	var j, ae, af, ag, ah, ai int32
	var c, s, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int64
	var u, v, aw, ax, ay, az, aA, aB, w, aC, aD, aE, aF, aG, x, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, y, z, A, B, aR, n, C int64
	var D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, E, F, a4, a5, G, H, k, a6, I float64
	J = m.G0
	b = J - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	l = o + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	f = b + 400
	h = b + 336
	N = m.G0
	d = N - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto l
	}
	if p != 33 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	Fn8721(m, d+32, d+16)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = an
	Fn8779(m, f, d)
	a = m.M
c:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(t+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(a3))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+496, 4)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn10157(m, b+480, b+304, 376, 5475984)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9306(m, b+464, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	u = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn9895(m, b+528, b+256, b+240, b+224, 0, b+392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+512, b+208, 593312, 5476056)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	q = o + W
	a4 = *(*float64)(unsafe.Add(a, uint32(q)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	g = b + 376
	i = b + 192
	X = m.G0
	e = X - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto o
	}
	if r != 33 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE
	Fn8721(m, e+32, e+16)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	Fn8779(m, g, e)
	a = m.M
f:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if 1 < uint64(x+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+376))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if t == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	R = Fn10003(m, b+320)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(a5))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn9120(m, b+448, 4)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn10157(m, b+432, b+160, 376, 5476128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn9306(m, b+360, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	j = b + 112
	y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto i
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto r
	}
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	n = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9895(m, b+416, b+96, b+80, b+64, 1, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn9870(m, b+360, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10015(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if x == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	ab = Fn10003(m, b+176)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto g
k:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto j
i:
	a6 = *(*float64)(unsafe.Add(a, uint32(j)))
	I = a6
	goto k
r:
	k = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ge(k, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		I = k
		goto k
	}
u:
	aR = Fn9997(m, k)
	a = m.M
	n = aR
	goto j
s:
	B = 9221120237041090560
	goto t
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, d, A, B, C, D, E, h, i, F, G, H int32
	var I, J, K int32
	var c, j, k, L, N, O, P, Q, R, S, T, U, V, l, W, X int64
	var Y, Z, n, o, e, p, q, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, f int64
	var ar, as, r, s, t, u, v, at, au, av, g float64
	w = m.G0
	b = w - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(x-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	d = z + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	ar = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	as = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	P = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn9876(m, b+480, b+288, b+272, b+256, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = R
	Fn10157(m, b+464, b+224, 3152, 6132984)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9886(m, l0, b+208, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(l+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
e:
	m.G0 = b + 2576
	return
a:
	return
b:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn10157(m, b+320, b+160, 139696, 6133056)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+320))
	n = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if n != 1 {
		goto h
	}
	h = base.F64_eq(t, float64(1))
	if h != 0 {
		goto f
	}
	if h != 0 {
		goto i
	}
	u = float64(0)
j:
	f = 2
	g = u
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto e
g:
	if l == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	D = Fn10003(m, b+176)
	a = m.M
	if D != 0 {
		goto e
	}
	goto b
f:
	at = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = at
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	au = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn10157(m, b+400, b+80, 3152, 6133128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn10157(m, b+384, b+64, 594632, 6133200)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn10157(m, b+368, b+48, 183536, 6133272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn10157(m, b+352, b+32, 111736, 6133344)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9886(m, b+320, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	av = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = aq
	g = av
	goto c
h:
	o = 2
	if base.I32_wrap_i64(n) == 1 {
		goto k
	}
	f = o
	g = float64(0)
	goto c
i:
	u = float64(1)
	goto j
k:
	i = base.I32_trunc_sat_f64_u(t)
	if i == 1 {
		goto f
	}
	if i == 1 {
		goto l
	}
	v = float64(0)
m:
	f = o
	g = v
	goto c
l:
	v = float64(1)
	goto m
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, h, f, g, A, B, C, D, E, F, G, H, I int32
	var i, J, K, L, N, O, P int32
	var d, j, Q, R, S, T, U, V, W, X, k, l, Y, Z, aa, ab int64
	var ac, n, ad, ae, e, o, af, ag, ah, ai, aj, ak, al, am, p, q int64
	var r, c, s, t, u, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, v, w, aB float64
	x = m.G0
	b = x - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(y-(b+480)) < 131073 {
		goto c
	}
	Fn8678(m, b+480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 1)
	a = m.M
	g = h + f
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = ax
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if A != 0 {
		goto d
	}
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ay) != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2544
	return
a:
	return
d:
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn8719(m, b+2528, b+272)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(az, float64(0)) != 0 {
		goto j
	}
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto k
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		goto e
	}
k:
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = Fn10113(m, D+4392, f)
	a = m.M
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(E)
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn9892(m, b+2528, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto l
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
i:
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto b
e:
	Fn10017(m, 42, 97192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	Fn3736(m, b+2528, b+256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(n+-1) {
		goto m
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	i = h + I
	aB = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aB
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn9870(m, b+448, b+224, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if ai&4294967167 != 67 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
o:
	p = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4692475658935205888
	Fn10143(m, b+432, 3, b+352)
	a = m.M
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	u = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn9118(m, b+336, b+160, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn10015(m, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if n == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	H = Fn10003(m, b+240)
	a = m.M
	if H != 0 {
		goto f
	}
	goto g
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn9072(m, b+400, b+176)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
l:
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto b
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, c, f, d, C, i, D, E, F, j, G, H, I int32
	var J, K, L, N, O, e, P, Q, k, R, S, T, U int32
	var l, n, o, V, W, X, Y, Z, aa, ab, ac, ad, p, ae, g, h int64
	var af, ag, ah, ai, aj, ak, al, am, q, r, s, t, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, u, ax, ay, az, v, w, aA, aB, aC, aD int64
	var x int64
	var aE, aF, aG, y, aH float64
	z = m.G0
	b = z - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 1)
	a = m.M
	d = c + f
	aE = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aE
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + C
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))))
	aF = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	Fn10157(m, b+432, b+320, 127168, 5837640)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	Fn9876(m, b+416, b+304, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + F
	p = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2816)))
	aG = *(*float64)(unsafe.Add(a, uint32(j)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn10157(m, b+400, b+240, 127168, 5837712)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ak
	Fn9876(m, b+400, b+224, b+208, b+192, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn10157(m, b+448, b+160, 473728, 5837784)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn8869(m, b+400, b+144, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	if I == 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn9166(m, b+416, b+96, 473728, b+80, 5837856, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn10113(m, N+7124, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	y = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = y
	Fn9120(m, b+400, 2)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	aH = *(*float64)(unsafe.Add(a, uint32(b)+432))
	e = c + base.I32_trunc_sat_f64_u(aH)
	P = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = y
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Q)
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if k != 0 {
		goto e
	}
	R = Fn10115(m, 839352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(R)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn9394(m, b+400, b+64, 2536368, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	w = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9304(m, b+400, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 2512
		return
	}
a:
	return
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
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto f
}
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, d, f, e, k, l, E, F, G, n, H, I, J int32
	var K, L, g, N, O, o, P, Q, R, h, i, p, S, T int32
	var q, r, U, c, V, W, s, t, X, u, v, j, w, x, y, Y int64
	var Z, z, aa, ab, ac, ad, ae, A, af, ag, ah, ai, aj, ak, al, am int64
	var an int64
	var ao, ap, aq, ar, as float64
	B = m.G0
	b = B - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(C-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	e = d + f
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = d + k
	ao = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(k)
	r = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	Fn10157(m, b+416, b+224, 129072, 2716440)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = -536561674247920
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = -536561674255056
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = -536561674256632
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = -536561674252656
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674252448
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = -536561674252480
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	Fn9895(m, b+384, b+208, b+192, b+176, 6, b+304)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+384))
	s = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ap
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + G
	aq = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aq
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Fn10157(m, b+384, b+160, 129072, 2716512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	w = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn9870(m, b+384, b+144, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+384))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ar
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = Fn10113(m, J+429, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(K)
	L = Fn10115(m, 140616)
	a = m.M
	Fn9120(m, b+384, 2)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	as = *(*float64)(unsafe.Add(a, uint32(b)+416))
	g = d + base.I32_trunc_sat_f64_u(as)
	N = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_convert_i32_u(L)
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if o != 0 {
		goto e
	}
	P = Fn10115(m, 140688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(P)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	Fn9394(m, b+384, b+96, 2117832, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	h = Fn10049(m, R, 72)
	a = m.M
	i = d + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	Fn10109(m, h, p, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(h)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn9309(m, b+400, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2512
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(o)
	goto f
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto h
}
func Fn3950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, n, e, f, y, g, l, z, o, p, q, A, c int32
	var B, C, D, E, h, F, r, G, H, I int32
	var d, J, K, L, N, O, P, s, i, t, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai, aj, ak int64
	var al, am, u, an, ao, ap, k, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD float64
	v = m.G0
	b = v - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto d
	}
	f = n
e:
	if f == 0 {
		g = n
		goto f
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = y
f:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[36])))
	if int32(uint32(l)>>16) != g {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	o = e + z
	p = l & 65535
	q = p << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	ax = *(*float64)(unsafe.Add(a, uint32(o+q+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ax
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	c = e + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	ay = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ay
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	az = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn9876(m, b+416, b+288, b+272, b+256, b+240)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	Fn10157(m, b+400, b+224, 111736, 5911656)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ad = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	Fn9876(m, b+368, b+208, b+192, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	aB = *(*float64)(unsafe.Add(a, uint32(c)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aB
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ag
	aC = *(*float64)(unsafe.Add(a, uint32(c)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aC
	Fn9120(m, b+464, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	Fn9876(m, b+448, b+144, b+128, b+112, b+96)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9120(m, b+432, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+432))
	h = e + base.I32_trunc_sat_f64_u(aD)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aA
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	if r != 0 {
		goto h
	}
	G = Fn10115(m, 871472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(G)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9394(m, b+368, b+80, 2583960, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2560
		return
	}
a:
	return
d:
	f = base.I32_trunc_sat_f64_u(aw)
	goto e
c:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	Fn9162(m, b+448, b+304, 871456, 5911584)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto i
}
func Fn3960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, c, e, d, H, n, I, J, o, p, K, L, N int32
	var O, P, f, Q, R, q, S, T, U, g, h, r, V, W int32
	var i, s, X, j, t, u, Y, Z, v, w, aa, x, y, k, z, l int64
	var A, B, ab, ac, C, ad, ae, af, ag, ah, D, ai, aj, ak, al, am int64
	var an, ao, ap, aq int64
	var ar, as, at, au, av float64
	E = m.G0
	b = E - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = c + e
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + H
	ar = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ar
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Fn10157(m, b+400, b+240, 129072, 2708736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	t = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn9870(m, b+368, b+224, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+368))
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = as
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = c + o
	at = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(o)
	w = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	Fn10157(m, b+368, b+176, 129072, 2708808)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	z = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	A = 4682073454302724096
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn9876(m, b+368, b+160, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+368))
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = au
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn10113(m, N+413, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(O)
	P = Fn10115(m, 131440)
	a = m.M
	Fn9120(m, b+368, 2)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	av = *(*float64)(unsafe.Add(a, uint32(b)+400))
	f = c + base.I32_trunc_sat_f64_u(av)
	Q = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(P)
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(R)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if q != 0 {
		goto e
	}
	S = Fn10115(m, 131472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(S)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn9394(m, b+368, b+96, 2105736, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	g = Fn10049(m, U, 72)
	a = m.M
	h = c + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn10109(m, g, r, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(g)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn9309(m, b+384, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W == 0 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2496
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto f
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto h
}
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, D, E, o, f, F, G, c, H int32
	var p, I, J, q, g, K, L, d int32
	var e, N, O, P, Q, R, S, T, U, V, W, h, X, Y, r, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, s, t, aj, ak, i, al, am int64
	var j, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var k, u, v, l, n float64
	w = m.G0
	b = w - 2416
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(x-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	Fn10157(m, b+320, b+272, 97528, 3892848)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	A = Fn10129(m, b+256, 102208, 10)
	a = m.M
	if A == 0 {
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	Fn10157(m, b+304, b+240, 97528, 3892920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	C = Fn10129(m, b+224, 102208, 10)
	a = m.M
	if C != 0 {
		goto f
	}
	v = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
h:
	m.G0 = b + 2416
	return
a:
	return
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn10157(m, b+2400, b+112, 97528, 3893136)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	p = Fn10129(m, b+96, 102240, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(p)
	if p == 0 {
		goto i
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	Fn10157(m, b+2400, b+80, 3152, 3893208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	Fn10157(m, b+2400, b+64, 3152, 3893280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = n
	if i != 1 {
		goto j
	}
	d = base.B2i32(j == 1) & base.F64_eq(l, n)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(d)
i:
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto h
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn10157(m, b+2400, b+208, 368, 3892992)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn10157(m, b+288, b+192, 368, 3893064)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = k
	r = *(*int64)(unsafe.Add(a, uint32(b)+296))
	u = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if h != 1 {
		goto k
	}
	c = base.B2i32(r == 1) & base.F64_eq(k, u)
c:
	v = base.F64_convert_i32_s(c)
	goto g
k:
	o = base.I32_wrap_i64(r)
	f = base.I32_wrap_i64(h)
	if f&-129 != 67 {
		goto l
	}
	if o&-129 == 67 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
		F = Fn10130(m, b+144, b+128)
		a = m.M
		c = F
		goto c
	}
l:
	if f != o {
		c = 0
		goto c
	}
	if f == 4 {
		ad = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
		G = Fn10146(m, b+176, b+160)
		a = m.M
		c = base.B2i32(G == 0)
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(k) == base.I32_trunc_sat_f64_u(u))
	goto c
j:
	q = base.I32_wrap_i64(j)
	g = base.I32_wrap_i64(i)
	if g&-129 != 67 {
		goto m
	}
	if q&-129 == 67 {
		an = *(*int64)(unsafe.Add(a, uint32(b)+2392))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+2384))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		*(*int64)(unsafe.Add(a, uint32(b))) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
		K = Fn10130(m, b+16, b)
		a = m.M
		d = K
		goto b
	}
m:
	if g != q {
		d = 0
		goto b
	}
	if g == 4 {
		ar = *(*int64)(unsafe.Add(a, uint32(b)+2392))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
		as = *(*int64)(unsafe.Add(a, uint32(b)+2384))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
		at = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
		au = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
		L = Fn10146(m, b+48, b+32)
		a = m.M
		d = base.B2i32(L == 0)
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn4055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, f, e, d, D, i, E, F, j, G, H, I, J int32
	var k, l, K, L, N, n, O, P int32
	var c, o, p, Q, R, S, T, U, q, r, s, V, W, X, t, u int64
	var v, Y, Z, aa, w, x, y, ab, ac, ad, g, ae, af, ag, ah, ai int64
	var aj, z, h, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA float64
	A = m.G0
	b = A - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(B-(b+560)) < 131073 {
		goto b
	}
	Fn8678(m, b+560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = f + e
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ax
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ay
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = f + D
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	az = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = az
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn10157(m, b+512, b+320, 721928, 5512920)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = U
	Fn10157(m, b+496, b+304, 722080, 5512992)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9120(m, b+480, 3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn10113(m, j+5941, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(G)
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Fn9217(m, b+432, b+288, b+272, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn10113(m, j+5942, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(I)
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 4694471684856479744
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn9217(m, b+432, b+240, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	l = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+l))) = k
	w = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l)
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn9432(m, b+432, b+192, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9876(m, b+544, b+144, b+128, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	n = f + N
	aA = *(*float64)(unsafe.Add(a, uint32(n)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = aA
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	Fn9876(m, b+432, b+80, b+64, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2608
	return
a:
	return
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto f
}
func Fn4736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, l, d, e, F, f, i, G, n, o, p, H, I int32
	var J, K, L, N, O, P, q, g, Q, h, j, R, r, s, t, S int32
	var T, U int32
	var c, V, W, X, Y, u, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, k, aq, ar, as, at, au, av, aw, v int64
	var w, ax, ay, x, y, az, aA, aB, aC, z int64
	var aD, aE, aF, A, B, aG, aH float64
	C = m.G0
	b = C - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto h
	}
	e = l
i:
	if e == 0 {
		f = l
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = F
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[41])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + G
	o = i & 65535
	p = o << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	aE = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aE
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	if base.I32_wrap_i64(u) != 72 {
		goto l
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+304))
	I = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aF))+12))
	if I == 0 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	Fn10157(m, b+256, b+144, 212544, 4066584)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9881(m, b+272, b+128, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
o:
	k = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	if 1 < uint64(k+-1) {
		goto p
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+288))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
e:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
q:
	m.G0 = b + 2384
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aD)
	goto i
c:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Fn9162(m, b+224, b+208, 455248, 4066512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+240, b+192, 212544, 6229536)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn9881(m, b+288, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto o
m:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn8734(m, b+272, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
d:
	q = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto r
	}
	g = q
s:
	if g == 0 {
		h = q
		goto t
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = Q
t:
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[42])))
	if int32(uint32(j)>>16) != h {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + R
	s = j & 65535
	t = s << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	aH = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aH
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn10157(m, b+224, b+48, 430584, 4066728)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
p:
	if k == 0 {
		goto e
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	P = Fn10003(m, b+80)
	a = m.M
	if P == 0 {
		goto e
	}
	goto d
r:
	g = base.I32_trunc_sat_f64_u(aG)
	goto s
f:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Fn9162(m, b+224, b+64, 455376, 4066656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, k, c, d, I, e, i, J, l, n, o, K, p int32
	var f, L, g, j, N, q, r, s, O, P, Q, R, S, t, T, U int32
	var V, W, X int32
	var h, Y, Z, aa, ab, ac, ad, u, v, ae, af, ag, ah, w, x, ai int64
	var aj, ak, al, y, am, an, ao, ap, aq, ar, z, as, at, au, A, B int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, C int64
	var aH, aI, aJ, aK, D, E, aL float64
	F = m.G0
	b = F - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+400)) < 131073 {
		goto d
	}
	Fn8678(m, b+400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto g
	}
	d = k
h:
	if d == 0 {
		e = k
		goto i
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
i:
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(i)>>16) != e {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + J
	n = i & 65535
	o = n << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	aI = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aI
j:
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	p = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto k
	}
	f = p
l:
	if f == 0 {
		g = p
		goto m
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = L
m:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[44])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + N
	r = j & 65535
	s = r << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	aK = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aK
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9870(m, b+384, b+224, b+208, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(y+-1) {
		goto o
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto b
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	t = c + l1
	aL = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aL
	z = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	Fn10157(m, b+336, b+128, 376, 3593400)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn8763(m, b+288, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = 4688568269487996928
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn9218(m, b+320, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9876(m, b+304, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2448
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(aH)
	goto h
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	Fn9162(m, b+304, b+256, 305904, 3593184)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto l
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	Fn9162(m, b+304, b+240, 304280, 3593256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
p:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R == 0 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn9166(m, b+368, b+160, 127936, b+144, 3593328, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
o:
	if y == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, f, c, C, D, j, k, d, E, F, l, G, H int32
	var n, e, I, J, o, K, L, N, O int32
	var g, p, P, Q, h, q, r, R, S, T, U, s, t, u, V, W int64
	var X, Y, Z, v, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, i int64
	var w, x, al, am, an, ao int64
	var ap, aq, ar, as, at, y, au, av, aw, ax float64
	z = m.G0
	b = z - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	ap = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = ap
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Fn10157(m, b+464, b+272, 487464, 5900136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+464))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ar = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = ar
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aq
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	as = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	Fn9876(m, b+368, b+256, b+240, b+224, b+208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if base.B2i32(s == 0) == 0 {
		goto c
	}
	y = float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = y
	j = Fn10106(m, 0, 2)
	a = m.M
	k = 3
	Fn9120(m, b+400, k)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = f + base.I32_trunc_sat_f64_u(au)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	F = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	if l != 0 {
		goto e
	}
	G = Fn10115(m, 867968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(G)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+320, b+192, 2580504, b+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10112(m, j, 0, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+j))) = 1
	n = 3
	Fn9120(m, b+384, n)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = f + base.I32_trunc_sat_f64_u(av)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(I)
	J = 18439
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695702588123774976
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if o != 0 {
		goto g
	}
	K = Fn10115(m, 868008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(K)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9394(m, b+320, b+144, 2580576, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn9876(m, b+320, b+112, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aw
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	ax = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ax
	al = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		m.G0 = b + 2544
		return
	}
a:
	return
c:
	at = *(*float64)(unsafe.Add(a, uint32(b)+368))
	y = base.F64_convert_i32_u(base.B2i32(s != 7) | base.B2i32(base.I32_trunc_sat_f64_u(at) != 0))
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto h
}
func Fn5491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, o, l, f, h, N, d, p, O, P, Q, R, S int32
	var T, U, V, W, q, g, i, X, e, r, Y, Z, aa, ab, ac, ad int32
	var j, ae, af, ag, ah, ai int32
	var c, s, aj, ak, al, am, an, t, ao, ap, aq, ar, as, at, au, av int64
	var u, v, aw, ax, ay, az, aA, aB, w, aC, aD, aE, aF, aG, x, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, y, z, A, B, aR, n, C int64
	var D, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, E, F, a4, a5, G, H, k, a6, I float64
	J = m.G0
	b = J - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	l = o + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	a2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	f = b + 400
	h = b + 336
	N = m.G0
	d = N - 48
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 6 {
		goto l
	}
	if p != 33 {
		goto m
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	Fn8721(m, d+32, d+16)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = an
	Fn8779(m, f, d)
	a = m.M
c:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(t+-1) {
		goto n
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+400))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(a3))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+496, 4)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	Fn10157(m, b+480, b+304, 376, 5477064)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9306(m, b+464, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	u = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn9895(m, b+528, b+256, b+240, b+224, 0, b+392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn10157(m, b+512, b+208, 639584, 5477136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	q = o + W
	a4 = *(*float64)(unsafe.Add(a, uint32(q)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	aC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	g = b + 376
	i = b + 192
	X = m.G0
	e = X - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto o
	}
	if r != 33 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE
	Fn8721(m, e+32, e+16)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aG
	Fn8779(m, g, e)
	a = m.M
f:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+384))
	if 1 < uint64(x+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+376))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if t == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	R = Fn10003(m, b+320)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(a5))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aa)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto f
g:
	Fn9120(m, b+448, 2)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn10157(m, b+432, b+160, 376, 5477208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn9306(m, b+360, b+144, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	j = b + 112
	y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto i
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto r
	}
	A = *(*int64)(unsafe.Add(a, uint32(j)))
	if 18444492273895866367 < uint64(A) {
		goto s
	}
	B = A
t:
	n = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9895(m, b+416, b+96, b+80, b+64, 1, b+352)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn9870(m, b+360, b+48, b+32, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn10015(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if x == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	ab = Fn10003(m, b+176)
	a = m.M
	if ab == 0 {
		goto h
	}
	goto g
k:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto j
i:
	a6 = *(*float64)(unsafe.Add(a, uint32(j)))
	I = a6
	goto k
r:
	k = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_ge(k, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		I = k
		goto k
	}
u:
	aR = Fn9997(m, k)
	a = m.M
	n = aR
	goto j
s:
	B = 9221120237041090560
	goto t
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, n, J, j, h, o, k, l, c, p, K, L, q int32
	var N, O, P, Q, r, R, S, T, f, U, V, W int32
	var g, s, X, Y, Z, aa, d, ab, ac, ad, ae, e, t, u, af, ag int64
	var ah, ai, aj, v, w, x, ak, y, al, z, A, i, am, an, ao, ap int64
	var B, aq, ar, as, at, au, av int64
	var aw, ax, C, D, E, F float64
	G = m.G0
	b = G - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(H-(b+320)) < 131073 {
		goto j
	}
	Fn8678(m, b+320)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = 0
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if s == 72 {
		j = n
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn9115(m, b+304, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10116(m, b+160)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+304))
	j = base.I32_trunc_sat_f64_u(ax)
k:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	o = base.I32_trunc_sat_f64_u(aw)
	k = h + o
	l = h + j
	c = n
b:
	if s != 72 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if p <= c {
		goto c
	}
	if uint32(p) <= uint32(c) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(K) <= uint32(c) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+L+c<<3)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	if base.I32_wrap_i64(x) != 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(o)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn9424(m, b+272, b+96, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	f = c + 1
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn9870(m, b+208, b+80, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(B+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+208))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		c = f
		goto b
	}
g:
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9905(m, b+256, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		c = f
		goto b
	}
a:
	return
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	goto e
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if ah != 0 {
		goto p
	}
	if j == 0 {
		goto q
	}
p:
	Fn10117(m)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9116(m, b+256, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
q:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2368
	return
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn9207(m, b+256, b+144)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(O) < 3 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(P) <= 2 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+Q)+16))
	if e == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(e) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
i:
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(u+-1) {
		goto s
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		f = c
		goto f
	}
	goto c
m:
	if d&4398046511104 != 0 {
		q = b + 256
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	goto i
r:
	if e&4398046511104 != 0 {
		r = b + 224
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto i
s:
	if u == 0 {
		f = c
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	R = Fn10003(m, b+128)
	a = m.M
	if R == 0 {
		f = c
		goto f
	}
	goto c
o:
	if B == 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	V = Fn10003(m, b+32)
	a = m.M
	if V != 0 {
		c = f
		goto b
	}
	goto g
	goto g
}
func Fn5711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, g, e, C, D, j, f, E, k, F, G, H, l int32
	var I, J, K, n, d, L, N, o, O, P, p, c, Q, q, R, S int32
	var h, T, U, V, W, X, Y, Z, aa, r, ab, ac, ad, s, t, ae int64
	var u, af, ag, ah, ai, aj, ak, al, v, am, an, ao, ap, aq, w, ar int64
	var as, at int64
	var au, av, aw, ax, ay, i, az, aA, x, aB, y, aC, aD float64
	z = m.G0
	b = z - 2464
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + l1
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	au = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = au
	Fn9120(m, b+320, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	Fn9876(m, b+2448, b+208, b+192, b+176, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	aw = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	j = 3
	Fn9120(m, b+304, j)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = g + base.I32_trunc_sat_f64_u(ax)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aa)
	E = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693365232561553408
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = av
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aw
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	if k != 0 {
		goto c
	}
	F = Fn10115(m, 644008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(F)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	Fn9394(m, b+2448, b+144, 2396328, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn3499(m, b+2448, l1, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	i = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = i
	u = base.I64_extend_i32_u(l) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = i
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10157(m, b+2448, b+96, 621792, 4642224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	Fn2992(m, b+2432, l1, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	al = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	aA = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	n = 5
	Fn9120(m, b+240, n)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = g + base.I32_trunc_sat_f64_u(x)
	L = 49922
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(L)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aA
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	if o != 0 {
		goto e
	}
	O = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn9394(m, b+2416, b+48, 2378112, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = aB
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	p = 5
	Fn9120(m, l0, p)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = g + base.I32_trunc_sat_f64_u(aC)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ay
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ap)
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(Q)
	aD = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aD
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aq)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	if q != 0 {
		goto g
	}
	R = Fn10115(m, 644048)
	a = m.M
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(R)
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9394(m, b+2448, b+16, 2396400, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = b + 2464
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(k)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	y = x
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto h
}
func Fn5893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, d, h, H, I, n, e, p, J, K, L, N, o int32
	var f, q, O, P, r, g, s, Q, R int32
	var c, t, S, i, u, j, v, T, U, V, w, W, X, Y, x, Z int64
	var aa, k, y, l, z, ab, ac, ad, A, ae, af, ag, ah, B, ai, aj int64
	var ak int64
	var al, am, C, an, ao, D, ap float64
	E = m.G0
	b = E - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	h = d + l1
	al = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = al
	t = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	Fn10157(m, b+480, b+240, 129072, 2749920)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	u = 4682310948814323712
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	v = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	Fn9876(m, b+464, b+224, b+208, b+192, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+464))
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	n = 2
	Fn9120(m, b+464, n)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = d + base.I32_trunc_sat_f64_u(C)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = am
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if p != 0 {
		goto c
	}
	J = Fn10115(m, 169848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(J)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	W = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn9394(m, b+336, b+160, 2153760, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	an = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = an
	x = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	Fn10157(m, b+432, b+128, 129072, 2749992)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	y = 4682324692709670912
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	z = 4682000336779476992
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	Fn9876(m, b+336, b+112, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+336))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	o = 2
	Fn9120(m, b+416, o)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = d + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ao
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if q != 0 {
		goto e
	}
	O = Fn10115(m, 169880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(O)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn9394(m, b+336, b+48, 2153832, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	r = 2
	Fn9120(m, l0, r)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = d + base.I32_trunc_sat_f64_u(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = C
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if s != 0 {
		goto g
	}
	Q = Fn10115(m, 169912)
	a = m.M
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(Q)
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn9394(m, b+336, b+16, 2153904, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	m.G0 = b + 2560
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto h
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, h, c, i, f, H, I, J, d, K, L, N, O int32
	var P, Q, R, S, T, U, V, g, W, X, Y, Z, aa, ab int32
	var e, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int64
	var ac, ad, z, ae, af, A, B, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, C, aq, D float64
	E = m.G0
	b = E - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	if i|128 != 195 {
		goto c
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)+472))
	f = h + base.I32_trunc_sat_f64_u(am)
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 1 {
		goto c
	}
	if i != 195 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	d = I
f:
	switch d + -46 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if uint32(d+-49) < 9 {
		goto i
	}
	if d == 73 {
		goto j
	}
	if d != 78 {
		goto c
	}
	Fn5922(m, b+288, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 4693146842064486400
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	Fn5924(m, b+288, l1, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn5923(m, l0, l1, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 2400
	return
a:
	return
c:
	Fn5922(m, b+336, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn5925(m, b+176, l1, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn10015(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	d = J
	goto f
j:
	Fn5922(m, b+288, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 4693146567186579456
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn5924(m, b+288, l1, b+112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = C
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(g)
	if g != 4 {
		goto k
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	z = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9070(m, b+304, 2, b+80, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	B = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn5923(m, l0, l1, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Fn5922(m, b+320, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = ap
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto m
	}
	Fn10056(m, l1)
	a = m.M
m:
	T = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693146361028149248
	Fn10056(m, l1)
	a = m.M
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto b
h:
	Fn5922(m, b+320, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = ao
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto n
	}
	Fn10056(m, l1)
	a = m.M
n:
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693146292308672512
	Fn10056(m, l1)
	a = m.M
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto b
g:
	Fn5922(m, b+320, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = an
	q = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto o
	}
	Fn10056(m, l1)
	a = m.M
o:
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4693146086150242304
	Fn10056(m, l1)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto b
k:
	if g == 1 {
		D = C
		goto p
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9067(m, b+288, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+288))
	D = aq
p:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_mul(D, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto l
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, o, c, d, P, e, k, Q, p, q, r, R, S int32
	var T, s, t, U, u, f, V, g, l, W, v, w, x, X, Y, Z int32
	var y, h, aa, i, n, ab, z, A, B, ac, ad int32
	var j, ae, af, ag, ah, C, D, ai, aj, E, ak, al, F, G, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var H, I, aE, aF, aG, aH int64
	var aI, aJ, J, K, aK, aL, aM, aN, aO float64
	L = m.G0
	b = L - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(N-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto i
	}
	d = o
j:
	if d == 0 {
		e = o
		goto k
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = P
k:
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[57])))
	if int32(uint32(k)>>16) != e {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + Q
	q = k & 65535
	r = q << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	aJ = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aJ
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn9900(m, b+272, b+176, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(E+-1) {
		goto m
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+272))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
b:
	y = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aA == 7 {
		goto n
	}
	h = y
o:
	if h == 0 {
		i = y
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aa
p:
	if i == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(n)>>16) != i {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + ab
	A = n & 65535
	B = A << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aO = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aO
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9905(m, b+224, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aH
		m.G0 = b + 2336
		return
	}
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(aI)
	goto j
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn9162(m, b+224, b+192, 440760, 5776872)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+280))
	t = base.B2i32(2 < uint32(s&-5)) & base.B2i32(s&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(t)
	if t == 0 {
		goto b
	}
	F = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	am = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	Fn8774(m, b+224, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(aK, float64(0)) != 0 {
		goto b
	}
	u = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto q
	}
	f = u
r:
	if f == 0 {
		g = u
		goto s
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
s:
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[59])))
	if int32(uint32(l)>>16) != g {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + W
	w = l & 65535
	x = w << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aM = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aM
t:
	as = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	Fn10157(m, b+240, b+80, 111736, 5777016)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	Fn9905(m, b+224, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
m:
	if E == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	T = Fn10003(m, b+144)
	a = m.M
	if T == 0 {
		goto b
	}
	goto e
q:
	f = base.I32_trunc_sat_f64_u(aL)
	goto r
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn9162(m, b+224, b+96, 726568, 5776944)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto t
n:
	h = base.I32_trunc_sat_f64_u(aN)
	goto o
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn9162(m, b+224, b+32, 440760, 5777088)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, i, j, e, d, k, w, x, l, y, z, A, B int32
	var C, D, E, F, G, H, I int32
	var c, n, o, p, h, J, K, L, N, O, P, Q, R, f, S, T int64
	var U, V, W, X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, g, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, r, s float64
	t = m.G0
	b = t - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 3
	e = Fn10114(m, l1, j)
	a = m.M
	d = i + e
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ay
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	az = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = az
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	aA = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aA
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		goto e
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = base.I32_trunc_sat_f64_u(aB)
	if h != 7 {
		goto k
	}
	if k == 0 {
		goto e
	}
k:
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn10113(m, w+4537, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(x)
	l = base.I32_wrap_i64(h)
	if l == 81 {
		goto l
	}
	if l != 72 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+k)+12))
	if y == 0 {
		goto n
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn10157(m, b+384, b+160, 266656, 4410888)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn9870(m, b+400, b+144, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
o:
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
f:
	m.G0 = b + 2480
	return
a:
	return
g:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto f
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	Fn9629(m, b+400, b+208, b+192, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn10157(m, b+368, b+48, 266656, 6249480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
l:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	Fn8778(m, b+336, b+304)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(q+-1) {
		goto p
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+336))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
	goto b
n:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9195(m, b+400, b+96, b+80, b+64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto o
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	Fn10157(m, b+384, b+272, 266656, 4410960)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	Fn9870(m, b+400, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
p:
	if q == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	C = Fn10003(m, b+288)
	a = m.M
	if C == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4648066659167240192
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 724288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2479920, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5491680)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn7092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, p, c, e, E, f, k, F, q, r, s, G, H int32
	var I, J, K, g, h, t, L, N, O, u, i, P, j, l, Q, v int32
	var w, x, R, S, T int32
	var d, U, V, W, X, y, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, z, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, n, o, aA, aB, aC, aD, aE, aF, A int64
	var aG, aH, aI, aJ, aK float64
	B = m.G0
	b = B - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(C-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U == 7 {
		goto e
	}
	e = p
f:
	if e == 0 {
		f = p
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = E
g:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[61])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + F
	r = k & 65535
	s = r << 3
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	aH = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aH
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	Y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Y
	if base.I32_wrap_i64(y) != 72 {
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+352))
	H = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(aI))+12))
	if H == 0 {
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn10157(m, b+304, b+160, 111680, 4193304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	Fn9870(m, b+320, b+144, b+128, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
l:
	u = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto m
	}
	i = u
n:
	if i == 0 {
		j = u
		goto o
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = P
o:
	if j == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[62])))
	if int32(uint32(l)>>16) != j {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	v = c + Q
	w = l & 65535
	x = w << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	aK = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aK
p:
	n = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto q
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
r:
	m.G0 = b + 2416
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(aG)
	goto f
c:
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Fn9162(m, b+272, b+240, 463288, 4193232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn10157(m, b+288, b+224, 111680, 6236880)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	Fn9870(m, b+336, b+208, b+192, b+176)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
j:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	g = Fn10049(m, K, 72)
	a = m.M
	h = c + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn10109(m, g, t, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(g)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9301(m, b+320, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
m:
	i = base.I32_trunc_sat_f64_u(aJ)
	goto n
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn9162(m, b+272, b+48, 289144, 4193376)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
q:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto r
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681373615151644672
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 721808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2476392, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5484840)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, H, j, I, J, k, l, g, h, n, K, L, e int32
	var N, o, O, P, Q, R, S, T, U int32
	var c, V, W, p, X, Y, Z, aa, ab, q, ac, ad, ae, r, af, ag int64
	var ah, f, s, t, ai, aj, ak, al, am, an, u, ao, ap, aq, ar, v int64
	var w, d, x, y, z, A, as, at int64
	var au, B, i, av, aw, C, D float64
	E = m.G0
	b = E - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	V = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	Fn10157(m, b+512, b+288, 368, 2725656)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = au
	p = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	X = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	j = 195
	I = Fn10129(m, b+272, 96600, 8)
	a = m.M
	if I == 0 {
		goto f
	}
	g = j
	i = float64(149480)
c:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	n = h + l1
	av = *(*float64)(unsafe.Add(a, uint32(n)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = av
	q = int64(*(*uint8)(unsafe.Add(a, uint32(n)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	ac = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	Fn10157(m, b+496, b+224, 6328, 2725728)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn10157(m, b+480, b+208, 111688, 2725800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9120(m, b+464, 2)
	a = m.M
	aw = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = h + base.I32_trunc_sat_f64_u(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = i
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(N)
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	if o != 0 {
		goto g
	}
	O = Fn10115(m, 149504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(O)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	af = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn9394(m, b+432, b+192, 2128704, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	s = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn9933(m, b+416, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(u+-1) {
		goto i
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto d
	}
e:
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	x = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	y = 4684377755796635648
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	A = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9125(m, b+368, b+64, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn10015(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	J = Fn10129(m, b+256, 123824, 3)
	a = m.M
	if J != 0 {
		g = j
		i = float64(149488)
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	k = Fn10129(m, b+240, 123880, 6)
	a = m.M
	if k != 0 {
		goto j
	}
	B = float64(0)
k:
	if k != 0 {
		goto l
	}
	l = 0
m:
	g = l
	i = B
	goto c
j:
	B = float64(111672)
	goto k
l:
	l = -61
	goto m
g:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto h
d:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
o:
	m.G0 = b + 2592
	return
i:
	if u == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	R = Fn10003(m, b+80)
	a = m.M
	if R == 0 {
		goto e
	}
	goto d
n:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto o
}
func Fn8371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, l, c, e, I, f, i, J, n, o, p, K, L int32
	var q, N, O, P, Q, R, S, r, g, T, h, j, U, s, t, u int32
	var V, v, W, X int32
	var d, Y, Z, aa, ab, w, x, ac, ad, ae, af, y, ag, ah, ai, z int64
	var A, aj, ak, al, am, B, C, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, k, D, E, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ float64
	F = m.G0
	b = F - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y == 7 {
		goto e
	}
	e = l
f:
	if e == 0 {
		f = l
		goto g
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[65])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + J
	o = i & 65535
	p = o << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	aG = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aG
h:
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn9881(m, b+448, b+256, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = c + l1
	aH = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aH
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af
	y = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	Fn10157(m, b+400, b+224, 376, 3515424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	Fn8763(m, b+352, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	A = 4688741305130418176
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn9218(m, b+384, b+192, b+176, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	an = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	Fn9870(m, b+368, b+144, b+128, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if R == 0 {
		goto i
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn9166(m, b+304, b+96, 174056, b+80, 3515496, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av == 7 {
		goto j
	}
	g = r
k:
	if g == 0 {
		h = r
		goto l
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = T
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[66])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + U
	t = j & 65535
	u = t << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	v = s + u + j&65528 + 8
	k = aw
m:
	aJ = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	D = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2512
		return
	}
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(aF)
	goto f
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	Fn9162(m, b+416, b+272, 244960, 3515352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = base.I32_trunc_sat_f64_u(aI)
	goto k
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn9162(m, b+304, b+64, 245008, 3515568)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	v = b + 304
	k = az
	goto m
}
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4681376913686528000
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 721784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2476320, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5484768)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4685522897156964352
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 722712)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2477616, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5487288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn8638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, l, g, h, C, D, o, E, F, G, H, e, i int32
	var I, c, p, J, K, L, N, O, P, Q, R, S int32
	var d, T, q, U, V, W, j, r, X, Y, Z, k, aa, ab, ac, ad int64
	var ae, af, s, ag, ah, ai, aj, ak, al, t, am, an, ao, ap, aq, ar int64
	var as, at, u, v, w, au, n, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, f, aK, x, y float64
	z = m.G0
	b = z - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	g = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	Fn9120(m, b+480, 2)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	h = l + base.I32_trunc_sat_f64_u(aI)
	C = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4647925921678884864
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	if o != 0 {
		goto h
	}
	E = Fn10115(m, 727120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(E)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn9394(m, b+368, b+296, 2484888, b+280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	aa = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	f = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ah
	e = b + 320
	i = b + 152
	I = m.G0
	c = I - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p == 6 {
		goto j
	}
	if p != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	Fn8721(m, c+32, c+16)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(t+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(o)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(aK))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(L)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	Fn10157(m, b+416, b+120, 376, 5501904)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = s + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	n = w
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto p
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2560
	return
l:
	if t == 0 {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	N = Fn10003(m, b+136)
	a = m.M
	if N == 0 {
		goto f
	}
	goto e
b:
	n = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	au = Fn9997(m, f)
	a = m.M
	n = au
	goto g
n:
	w = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, e, at, au, J, av, aw, K, ax, ay, az, aA, L, N, aB, aC int64
	var aD, O, f, aE, aF, aG, aH, P, aI, aJ, aK, Q int64
	var aL, b, aM, aN, R, aO, S, T, aP, aQ, aR, s, t, g, aS, aT int32
	var U, aU, aV, n, aW, V, W, aX, aY, X, u, o, aZ, a0, h, i int32
	var a1, Y, p, v, c, a2, a3, a4, a5, a6, j, a7, a8, a9, Z, w int32
	var x, ba, aa, bb, ab, bc, y, ac, z, ad, ae, af, bd, ag, q, ah int32
	var A, ai, be, B, bf, bg, bh, bi, aj, ak, bj, al, bk, am, an, d int32
	var r, C, D, E, ao, ap, bl, bm, F, aq, bn, bo, bp, bq, br, bs int32
	var bt, bu, ar, as, bv, G, k, bw, H, bx, I, by, bz, bA float64
	_, _, _ = aX, a8, bg
	l = 0
	aL = m.G0
	b = aL - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	aM = Fn10148(m, b+160, b+144)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	J = 4746794007244308480
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aN = Fn10148(m, b+128, b+112)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = base.I32_wrap_i64(K)
	if K != e {
		goto l
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = bt
m:
	as = base.F64_trunc(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = as
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = L
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	S = Fn10151(m, b+80, b+64)
	a = m.M
	if S != 2 {
		s = S
		goto f
	}
	if N == 2 {
		goto c
	}
	if N&4294967167 != 67 {
		goto c
	}
	if base.F64_ne(as, float64(0)) != 0 {
		goto c
	}
	T = base.I32_trunc_sat_f64_u(bv)
	if T != 0 {
		goto n
	}
	s = 1
f:
	t = 1
	if base.B2i32(aN < t)&(base.B2i32(uint32(aM) < 2)&base.B2i32(R == t))^t|base.B2i32(s == 0) != 0 {
		goto c
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 72 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	al = aS + base.I32_trunc_sat_f64_u(G) + 12
p:
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if bk != 0 {
		I = k
		goto g
	}
a:
	am = base.I32_trunc_sat_f64_u(G)
	if base.F64_gt(k, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(k)
q:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	C = r + am
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(D) <= uint32(d) {
		F = r
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(E) <= uint32(d) {
		F = r
		goto i
	}
	if uint32(D) < uint32(E) {
		goto r
	}
	ao = E
s:
	ap = (ao - d) << 3
	if ap == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	base.MemoryFill(m, r+bl+d<<3, int32(0), ap)
t:
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	F = bm
i:
	*(*int32)(unsafe.Add(a, uint32(F+am))) = d
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 240
	return
l:
	if R != 1 {
		goto u
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
v:
	bu = *(*float64)(unsafe.Add(a, uint32(b)+224))
	ar = bu
	goto m
u:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9062(m, b+224, b+96)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto v
	}
b:
	return
g:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aq = Fn9235(m, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if aq == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+aq)+16)))
	if bp&8 != 0 {
		goto j
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(by, float64(0)) != 0 {
		goto d
	}
	Fn10017(m, 42, 3272)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	Fn9084(m, b+224, b+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = bx
	goto g
n:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+T)))
	s = base.B2i32(aR == aP)
	goto f
o:
	aT = 0
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	if U == aT {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&28)+uint32(_consts[71])))
	if int32(uint32(aU)>>(uint(g)%32))&1 == 0 {
		goto a
	}
	aV = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(n+U)))
	if aW == aV {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	if V != 0 {
		ab = V
		goto w
	}
	W = b + 224
	aX = 0
	aY = m.G0
	X = 16
	u = aY - X
	m.G0 = u
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, _consts[70]))
	a0 = *(*int32)(unsafe.Add(a, uint32(o+aZ)))
	h = X
x:
	if h*3 < a0<<3+8 {
		h = h << 1
		goto x
	}
	i = h << 2
	if uint32(i) < 8193 {
		goto y
	}
	a1 = Fn10019(m, i, 0)
	a = m.M
	j = a1
e:
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = j
	if i == a7 {
		goto z
	}
	base.MemoryFill(m, o+j, int32(0), i)
z:
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = h
	a9 = *(*int32)(unsafe.Add(a, _consts[70]))
	Z = *(*int32)(unsafe.Add(a, uint32(o+a9)))
	if Z < 1 {
		goto A
	}
	w = 0
	x = 8
B:
	ba = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9038(m, u, x+ba, w)
	a = m.M
	aa = w + 1
	if Z != aa {
		w = aa
		x = x + 16
		goto B
	}
A:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(W))) = O
	m.G0 = u + 16
	bb = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = bb
w:
	bc = *(*int32)(unsafe.Add(a, _consts[73]))
	y = base.I32_trunc_sat_f64_u(G)
	ac = 2147483647
	if uint32(y) < uint32(ac) {
		goto C
	}
	z = ac
D:
	ad = (int32(uint32(z)>>16) ^ z) * 2146121005
	ae = (bc + -1) & (int32(uint32(ad)>>15) ^ g ^ ad)
	af = *(*int32)(unsafe.Add(a, uint32(n+ab+ae<<2)))
	if af == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[70]))
	ag = af
	q = bd
	ah = ae
E:
	A = n + q + ag<<4
	f = *(*int64)(unsafe.Add(a, uint32(A+-8)))
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	B = q
	H = base.F64_reinterpret_i64(f)
k:
	if base.I32_trunc_sat_f64_u(H) != y {
		goto G
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	if g == bf {
		al = A
		goto p
	}
G:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[72]))
	bi = *(*int32)(unsafe.Add(a, _consts[73]))
	aj = (bi + -1) & (ah + 1)
	ak = *(*int32)(unsafe.Add(a, uint32(n+bh+aj<<2)))
	if ak != 0 {
		ag = ak
		q = B
		ah = aj
		goto E
	}
	goto a
y:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>3))+uint32(_consts[74]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[21]))))
	v = Y * 12
	c = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if uint32(a2) <= uint32(c) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = c + p
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[24]))
	a5 = 254
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(c)>>4)))) = uint8(a5)
	if p == a3 {
		j = c
		goto e
	}
	base.MemoryFill(m, o+c, int32(0), p)
	j = c
	goto e
H:
	a6 = Fn10019(m, p, 0)
	a = m.M
	j = a6
	goto e
C:
	z = y
	goto D
F:
	if f&4398046511104 != 0 {
		ai = b + 224
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		be = *(*int32)(unsafe.Add(a, _consts[70]))
		bw = *(*float64)(unsafe.Add(a, uint32(b)+224))
		B = be
		H = bw
		goto k
	}
	B = q
	H = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto k
h:
	if base.F64_gt(k, float64(0)) != 0 {
		goto I
	}
	an = 0
J:
	d = an
	goto q
I:
	an = -1
	goto J
r:
	ao = D
	goto s
j:
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = I
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9322(m, b+224, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(bz, I) != 0 {
		goto d
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(bA, float64(0)) != 0 {
		goto d
	}
	Fn10017(m, 42, 3456)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, ax, ay, az, aA, J, aB, aC, D, K, aD, aE, aF, aG, aH int64
	var aI, b, i, L, aJ, N, s, aK, t, u, O, o, P, Q, p, R int32
	var E, aL, S, F, q, aM, aN, j, T, U, V, W, k, aO, aP, X int32
	var Y, Z, aa, v, ab, ac, G, ad, ae, af, ag, w, aQ, ah, ai, aR int32
	var aj, ak, x, aS, aT, al, aU, aV int32
	var aW, y, aX, aY, l, H, am, an, z, A, ao, c, ap, aq, d, aZ float64
	var a0, n, I, ar, as, B, C, at, e, au, av, f, g, h, a1, aw float64
	r = 0
	aI = m.G0
	b = aI - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i+-92) <= 4294967283 {
		goto q
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	L = b + 96
	aJ = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(L)))
	s = N + base.I32_trunc_sat_f64_u(aW)
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(N+(aK-t)+-4)))
	if aJ <= u {
		goto r
	}
	q = -1
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM != 1 {
		goto s
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = aX
t:
	if 0 < q {
		goto u
	}
	j = 0
v:
	H = float64(0)
	if base.F64_gt(l, H)|base.F64_lt(l, H) != 1 {
		A = H
		goto h
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = l
		goto w
	}
	am = float64(0)
	an = base.F64_trunc(l)
	if base.F64_eq(an, am) != 0 {
		A = am
		goto h
	}
	z = an
w:
	if base.F64_lt(z, float64(0)) != 0 {
		goto x
	}
	A = z
h:
	ao = base.F64_convert_i32_u(j)
	if base.F64_gt(A, ao) != 0 {
		goto y
	}
	c = A
z:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	k = base.I32_trunc_sat_f64_s(c)
b:
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if J != 0 {
		goto A
	}
	g = base.F64_convert_i32_u(j)
B:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto j
	}
	G = base.I32_trunc_sat_f64_s(g)
C:
	if k < G {
		goto D
	}
	h = float64(0)
E:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto k
	}
	af = base.I32_trunc_sat_f64_s(h)
F:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = ag + base.I32_trunc_sat_f64_u(a1)
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ai = aQ - ah + -4
	aR = *(*int32)(unsafe.Add(a, uint32(ag+ai)+4))
	if uint32(i) < 83 {
		x = 1
		goto c
	}
	if 85 <= uint32(i) {
		goto G
	}
	x = 2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(ai)
	if -1 < aR {
		goto H
	}
	D = 14
I:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(x*k + ah)
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	al = base.B2i32(aS&aT < 0) & base.B2i32(J == 0)
	if al != 0 {
		goto J
	}
	aw = base.F64_convert_i32_s(af)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aw
	K = base.I64_extend_i32_u(al ^ 1)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	Fn9098(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	m.G0 = b + 176
	return
q:
	Fn10017(m, 42, 52456)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < O {
		F = O
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 83 <= o {
		goto L
	}
	p = 1
f:
	R = -1
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if R < E {
		goto M
	}
	if u < t {
		F = R
		goto e
	}
	y = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(p)))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto l
	}
	q = base.I32_trunc_sat_f64_s(y)
	goto a
e:
	q = F
	goto a
L:
	if !(85 <= uint32(o)) {
		p = 2
		goto f
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto f
	}
	if o == 90 {
		goto N
	}
	P = 8
O:
	if o == 89 {
		goto P
	}
	Q = P
Q:
	p = Q
	goto f
N:
	P = 4
	goto O
P:
	Q = 2
	goto Q
M:
	if u < E*p+t {
		goto R
	}
	S = E
S:
	F = S
	goto e
l:
	aL = Fn10005(m, y)
	a = m.M
	q = aL
	goto a
R:
	S = -1
	goto S
s:
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn9062(m, b+160, b+80)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		aY = *(*float64)(unsafe.Add(a, uint32(b)+160))
		l = aY
		goto t
	}
d:
	return
u:
	j = q
	goto v
i:
	if base.F64_lt(c, float64(0)) != 0 {
		goto T
	}
	V = 2147483647
U:
	if base.F64_ne(c, c) != 0 {
		goto V
	}
	W = V
W:
	k = W
	goto b
x:
	ap = float64(0)
	aq = base.F64_add(z, base.F64_convert_i32_u(j))
	if base.F64_lt(aq, ap) != 0 {
		goto X
	}
	d = aq
Y:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto m
	}
	k = base.I32_trunc_sat_f64_s(d)
	goto b
y:
	c = ao
	goto z
m:
	if base.F64_lt(d, float64(0)) != 0 {
		goto Z
	}
	T = 2147483647
aa:
	if base.F64_ne(d, d) != 0 {
		goto ab
	}
	U = T
ac:
	k = U
	goto b
X:
	d = ap
	goto Y
Z:
	T = -2147483648
	goto aa
ab:
	U = 0
	goto ac
T:
	V = -2147483648
	goto U
V:
	W = 0
	goto W
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO != 1 {
		goto ad
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = aZ
ae:
	I = float64(0)
	if base.F64_gt(n, I)|base.F64_lt(n, I) != 1 {
		C = I
		goto n
	}
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		B = n
		goto af
	}
	ar = float64(0)
	as = base.F64_trunc(n)
	if base.F64_eq(as, ar) != 0 {
		C = ar
		goto n
	}
	B = as
af:
	if base.F64_lt(B, float64(0)) != 0 {
		goto ag
	}
	C = B
n:
	at = base.F64_convert_i32_u(j)
	if base.F64_gt(C, at) != 0 {
		goto ah
	}
	e = C
ai:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	v = base.I32_trunc_sat_f64_s(e)
g:
	g = base.F64_convert_i32_s(v)
	goto B
ad:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	Fn9062(m, b+160, b+64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+160))
	n = a0
	goto ae
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aj
	}
	Z = 2147483647
ak:
	if base.F64_ne(e, e) != 0 {
		goto al
	}
	aa = Z
am:
	v = aa
	goto g
ag:
	au = float64(0)
	av = base.F64_add(B, base.F64_convert_i32_u(j))
	if base.F64_lt(av, au) != 0 {
		goto an
	}
	f = av
ao:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto p
	}
	v = base.I32_trunc_sat_f64_s(f)
	goto g
ah:
	e = at
	goto ai
p:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ap
	}
	X = 2147483647
aq:
	if base.F64_ne(f, f) != 0 {
		goto ar
	}
	Y = X
as:
	v = Y
	goto g
an:
	f = au
	goto ao
ap:
	X = -2147483648
	goto aq
ar:
	Y = 0
	goto as
aj:
	Z = -2147483648
	goto ak
al:
	aa = 0
	goto am
j:
	if base.F64_lt(g, float64(0)) != 0 {
		goto at
	}
	ab = 2147483647
au:
	if base.F64_ne(g, g) != 0 {
		goto av
	}
	ac = ab
aw:
	G = ac
	goto C
at:
	ab = -2147483648
	goto au
av:
	ac = 0
	goto aw
k:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ax
	}
	ad = 2147483647
ay:
	if base.F64_ne(h, h) != 0 {
		goto az
	}
	ae = ad
aA:
	af = ae
	goto F
D:
	h = base.F64_convert_i32_s(G - k)
	goto E
ax:
	ad = -2147483648
	goto ay
az:
	ae = 0
	goto aA
G:
	if !(87 <= uint32(i)) {
		x = 4
		goto c
	}
	if i == 90 {
		goto aB
	}
	aj = 8
aC:
	if i == 89 {
		goto aD
	}
	ak = aj
aE:
	x = ak
	goto c
aB:
	aj = 4
	goto aC
aD:
	ak = 2
	goto aE
H:
	D = 13
	goto I
J:
	aw = float64(0)
	goto K
}
func Fn9247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ew, c, bv, bw, bx, at, ex, d, b, by, K, L, N, ey, g, r int32
	var au, ez, O, bz, av, aw, ax, ay, eA, bA, P, az, bB, bC, bD, Q int32
	var bE, bF, bG, bH, aA, R, S, bI, bJ, aB, bK, bL, T, aC, bM, bN int32
	var aD, bO, bP, aE, eB, eC, s, eD, bQ, aF, eE, bR, t, eF, eG, bS int32
	var bT, eH, eI, eJ, bU, bV, bW, bX, bY, eK, eL, bZ, b0, aG, b1, aH int32
	var eM, b2, b3, b4, eN, eO, u, eP, b5, aI, eQ, b6, v, eR, eS, b7 int32
	var b8, eT, b9, eU, ca, eV, eW, eX, aJ, cb, eY, aK, aL, cc, h, aM int32
	var cd, eZ, ce, w, cf, cg, ch, ci, cj, ck, cl, e0, cm, cn, aN, co int32
	var cp, cq, cr, cs, aO, e1, U, V, ct, W, i, cu, aP, aQ, cv, cw int32
	var cx, e2, cy, cz, cA, cB, cC, cD, cE, cF, X, cG, aR, Y, cH, Z int32
	var aa, e3, j, x, aS, cI, ab, cJ, e4, aT, e5, aU, aV, aW, e6, cK int32
	var ac, aX, cL, cM, cN, ad, cO, cP, cQ, cR, aY, ae, af, cS, cT, aZ int32
	var cU, cV, ag, a0, cW, cX, a1, cY, cZ, ah, e7, e8, y, e9, c0, a2 int32
	var fa, c1, z, fb, fc, c2, c3, fd, fe, ff, c4, c5, c6, c7, fg, fh int32
	var c8, c9, a3, da, a4, fi, db, dc, ai, dd, de, df, fj, a5, a6, dg int32
	var k, a7, dh, fk, di, A, dj, dk, dl, dm, dn, do, dp, fl, dq, dr int32
	var a8, ds, dt, du, dv, dw, a9, fm, aj, ak, dx, al, l, dy, ba, bb int32
	var dz, dA, dB, fn, dC, dD, dE, dF, dG, dH, dI, dJ, am, dK, bc int32
	var fo, fp, an, B, n, dL, dM, C, e, fq, dN, D, dO, dP, dQ, ao float64
	var E, dR, dS, fr, fs, ft, fu, ap, F, o, dT, dU, G, f, fv, dV float64
	var H, dW, dX, dY, aq, fw, fx, fy float64
	var I, bd, p, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, be, bf int64
	var bg, bh, ea, eb, bi, bj, ar, bk, ec, bl, ed, fz, ee, fA, ef, J int64
	var bm, q, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, bn, bo, bp int64
	var bq, er, es, br, bs, as, bt, et, bu, eu, fB, ev int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ex, eB, eH, eI, eK, eN, eT, eU, eW, eY, e1, e7, fd, fe, fg, fj
	_ = fm
	ew = m.G0
	c = ew - 16
	m.G0 = c
	Fn8850(m, c, l2)
	a = m.M
	if l2 != 0 {
		goto E
	}
	bv = 35129984
F:
	fo = *(*float64)(unsafe.Add(a, uint32(bv)))
	bw = base.I32_trunc_sat_f64_u(fo)
	bx = 2147483647
	if uint32(bw) < uint32(bx) {
		goto G
	}
	at = bx
H:
	ex = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	if l2 != 0 {
		goto I
	}
	by = 35132232
J:
	K = *(*int32)(unsafe.Add(a, uint32(by)))
	if K < 1 {
		b2 = b
		goto K
	}
	L = 0
L:
	if l1 < 1 {
		goto M
	}
	N = d + at + L<<4
	ey = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = *(*int32)(unsafe.Add(a, uint32(N)+8))
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	au = (ey+-1)*g + r
	ez = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fp = *(*float64)(unsafe.Add(a, _consts[76]))
	an = base.F64_convert_i32_s(g)
	B = fp
	O = l0
N:
	bz = d + base.I32_trunc_sat_f64_u(B) + O<<3
	av = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if av < r {
		ao = B
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if au < aw {
		ao = B
		goto c
	}
	if r < aw {
		goto O
	}
	ax = r
P:
	ay = ax - r
	if g < 1 {
		goto e
	}
	if ay < 1 {
		goto e
	}
	eA = base.I32_rem_u_s(ay, g)
	e = base.F64_convert_i32_u(eA)
Q:
	if av < au {
		goto R
	}
	aC = au
S:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto f
	}
	aD = base.I32_trunc_sat_f64_s(e)
	dN = B
T:
	if aD != 0 {
		goto U
	}
	bO = 0
V:
	bP = bO + ax
	if aC < bP {
		ao = dN
		goto c
	}
	aE = bP
W:
	eB = 0
	eC = m.G0
	s = eC - 16
	m.G0 = s
	eD = *(*int32)(unsafe.Add(a, _consts[75]))
	bQ = (eD + 1) << 3
	aF = *(*int32)(unsafe.Add(a, _consts[77]))
	if bQ <= aF {
		goto X
	}
	if aF != 0 {
		goto Y
	}
	D = float64(4096)
Z:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto g
	}
	bR = base.I32_trunc_sat_f64_s(D)
aa:
	t = bR
ab:
	if t < bQ {
		t = t << 1
		goto ab
	}
	Fn8829(m, s, t)
	a = m.M
	fz = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dO = *(*float64)(unsafe.Add(a, uint32(s)))
	dP = *(*float64)(unsafe.Add(a, _consts[76]))
	if base.F64_eq(dP, float64(0)) != 0 {
		goto h
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[75]))
	bS = eG << 3
	if bS == eF {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bT+base.I32_trunc_sat_f64_u(dO), bT+base.I32_trunc_sat_f64_u(dP), bS)
h:
	*(*int64)(unsafe.Add(a, _consts[78])) = fz
	eH = 0
	*(*float64)(unsafe.Add(a, _consts[76])) = dO
	*(*int32)(unsafe.Add(a, _consts[77])) = t
X:
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ee
	*(*int64)(unsafe.Add(a, uint32(c))) = ee
	m.G0 = s + 16
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[75]))
	dQ = *(*float64)(unsafe.Add(a, _consts[76]))
	bU = eJ<<3 + base.I32_trunc_sat_f64_u(dQ)
	bV = 2147483647
	if uint32(bU) < uint32(bV) {
		goto ac
	}
	bW = bV
ad:
	bX = d + bW
	bY = ez + aE
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = eL + 1
	bZ = aE + g
	if bZ <= aC {
		aE = bZ
		goto W
	}
	ao = dQ
c:
	b0 = O + 1
	if b0 < O {
		goto ae
	}
	aG = b0
af:
	if aG < l1+l0 {
		B = ao
		O = aG
		goto N
	}
M:
	b1 = L + 1
	if b1 < L {
		goto ag
	}
	aH = b1
ah:
	if aH < K {
		L = aH
		goto L
	}
	eM = *(*int32)(unsafe.Add(a, _consts[75]))
	b2 = eM
K:
	b3 = 3
	b4 = l0 << (uint(b3) % 32)
	eN = 0
	eO = m.G0
	u = eO - 16
	m.G0 = u
	eP = *(*int32)(unsafe.Add(a, _consts[75]))
	b5 = (eP + l1) << (uint(b3) % 32)
	aI = *(*int32)(unsafe.Add(a, _consts[77]))
	if b5 <= aI {
		goto ai
	}
	if aI != 0 {
		goto aj
	}
	E = float64(4096)
ak:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto i
	}
	b6 = base.I32_trunc_sat_f64_s(E)
al:
	v = b6
am:
	if v < b5 {
		v = v << 1
		goto am
	}
	Fn8829(m, u, v)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dR = *(*float64)(unsafe.Add(a, uint32(u)))
	dS = *(*float64)(unsafe.Add(a, _consts[76]))
	if base.F64_eq(dS, float64(0)) != 0 {
		goto j
	}
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[75]))
	b7 = eS << 3
	if b7 == eR {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, b8+base.I32_trunc_sat_f64_u(dR), b8+base.I32_trunc_sat_f64_u(dS), b7)
j:
	*(*int64)(unsafe.Add(a, _consts[78])) = fA
	eT = 0
	*(*float64)(unsafe.Add(a, _consts[76])) = dR
	*(*int32)(unsafe.Add(a, _consts[77])) = v
ai:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ef
	*(*int64)(unsafe.Add(a, uint32(c))) = ef
	m.G0 = u + 16
	b9 = l1 << 3
	if b9 == 0 {
		goto an
	}
	eU = 0
	fr = *(*float64)(unsafe.Add(a, _consts[76]))
	ca = d + base.I32_trunc_sat_f64_u(fr)
	eV = *(*int32)(unsafe.Add(a, _consts[75]))
	base.MemoryCopy(m, ca+eV<<3, ca+b4, b9)
an:
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = eX + l1
	aJ = l1 - b + b2
	cb = aJ + b
	if aJ < 2 {
		goto ao
	}
	eY = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = *(*float64)(unsafe.Add(a, _consts[76]))
	aL = base.I32_trunc_sat_f64_u(fs)
	cc = aK + aL
	h = b + 1
ap:
	aM = h << 3
	cd = cc + aM
	eZ = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if h <= b {
		aN = aM
		goto k
	}
	w = aM
	cf = h + -1
aq:
	cg = cc + w
	ch = *(*int32)(unsafe.Add(a, uint32(cg+-8)))
	if ch <= ce {
		aN = w
		goto k
	}
	ci = aL + w
	cj = 2147483647
	if uint32(ci) < uint32(cj) {
		goto ar
	}
	ck = cj
as:
	cl = aK + ck
	e0 = *(*int32)(unsafe.Add(a, uint32(cg+-4)))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(cl))) = ch
	cm = w + -8
	cn = cf + -1
	if b <= cn {
		w = cm
		cf = cn
		goto aq
	}
	aN = cm
k:
	co = aN + aL
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto at
	}
	cq = cp
au:
	cr = aK + cq
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(cr))) = ce
	cs = h + 1
	if cs < h {
		goto av
	}
	aO = cs
aw:
	if aO < cb {
		h = aO
		goto ap
	}
ao:
	if aJ < 1 {
		aR = b
		goto ax
	}
	e1 = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	ft = *(*float64)(unsafe.Add(a, _consts[76]))
	V = base.I32_trunc_sat_f64_u(ft)
	ct = U + V
	W = U + (V + b<<3)
	i = b
	cu = b
ay:
	aP = i << 3
	aQ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if i <= b {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ct+aP+-4)))
	if cw+1 < cv {
		goto l
	}
	if aQ <= cw {
		X = i
		goto m
	}
	cx = aP + -8
	e2 = *(*int32)(unsafe.Add(a, uint32(ct+cx)))
	cy = cx + V
	cz = 2147483647
	if uint32(cy) < uint32(cz) {
		goto az
	}
	cA = cz
aA:
	cB = U + cA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(cB))) = e2
	X = i
m:
	cG = cu + 1
	if cG < cb {
		W = W + 8
		i = X
		cu = cG
		goto ay
	}
	aR = X
ax:
	*(*int32)(unsafe.Add(a, _consts[75])) = aR
	Y = aR - b
	cH = *(*int32)(unsafe.Add(a, _consts[75]))
	if K < 1 {
		db = cH
		goto aB
	}
	Z = 0
aC:
	if Y < 1 {
		goto aD
	}
	aa = d + at + Z<<4
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	j = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	aS = (e3+-1)*j + x
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fu = *(*float64)(unsafe.Add(a, _consts[76]))
	ap = base.F64_convert_i32_s(j)
	F = fu
	ab = b
aE:
	cJ = d + base.I32_trunc_sat_f64_u(F) + ab<<3
	e4 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aT = e4 - cI
	if aT < x {
		aq = F
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aU = e5 - cI
	if aS < aU {
		aq = F
		goto d
	}
	if x < aU {
		goto aF
	}
	aV = x
aG:
	aW = aV - x
	if j < 1 {
		goto n
	}
	if aW < 1 {
		goto n
	}
	e6 = base.I32_rem_u_s(aW, j)
	f = base.F64_convert_i32_u(e6)
aH:
	if aT < aS {
		goto aI
	}
	a0 = aS
aJ:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto o
	}
	a1 = base.I32_trunc_sat_f64_s(f)
	dV = F
aK:
	if a1 != 0 {
		goto aL
	}
	cY = 0
aM:
	cZ = cY + aV
	if a0 < cZ {
		aq = dV
		goto d
	}
	ah = cZ
aN:
	e7 = 0
	e8 = m.G0
	y = e8 - 16
	m.G0 = y
	e9 = *(*int32)(unsafe.Add(a, _consts[75]))
	c0 = (e9 + 1) << 3
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	if c0 <= a2 {
		goto aO
	}
	if a2 != 0 {
		goto aP
	}
	H = float64(4096)
aQ:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c1 = base.I32_trunc_sat_f64_s(H)
aR:
	z = c1
aS:
	if z < c0 {
		z = z << 1
		goto aS
	}
	Fn8829(m, y, z)
	a = m.M
	fB = *(*int64)(unsafe.Add(a, uint32(y)+8))
	dW = *(*float64)(unsafe.Add(a, uint32(y)))
	dX = *(*float64)(unsafe.Add(a, _consts[76]))
	if base.F64_eq(dX, float64(0)) != 0 {
		goto q
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[75]))
	c2 = fc << 3
	if c2 == fb {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c3+base.I32_trunc_sat_f64_u(dW), c3+base.I32_trunc_sat_f64_u(dX), c2)
q:
	*(*int64)(unsafe.Add(a, _consts[78])) = fB
	fd = 0
	*(*float64)(unsafe.Add(a, _consts[76])) = dW
	*(*int32)(unsafe.Add(a, _consts[77])) = z
aO:
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(c))) = ev
	m.G0 = y + 16
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[75]))
	dY = *(*float64)(unsafe.Add(a, _consts[76]))
	c4 = ff<<3 + base.I32_trunc_sat_f64_u(dY)
	c5 = 2147483647
	if uint32(c4) < uint32(c5) {
		goto aT
	}
	c6 = c5
aU:
	c7 = d + c6
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(c7))) = ah
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = fh + 1
	c8 = ah + j
	if c8 <= a0 {
		ah = c8
		goto aN
	}
	aq = dY
d:
	c9 = ab + 1
	if c9 < ab {
		goto aV
	}
	a3 = c9
aW:
	if a3 < Y+b {
		F = aq
		ab = a3
		goto aE
	}
aD:
	da = Z + 1
	if da < Z {
		goto aX
	}
	a4 = da
aY:
	if a4 < K {
		Z = a4
		goto aC
	}
	fi = *(*int32)(unsafe.Add(a, _consts[75]))
	db = fi
aB:
	dc = db - cH
	ai = dc + Y
	dd = ai << 3
	if dd == 0 {
		goto aZ
	}
	fw = *(*float64)(unsafe.Add(a, _consts[76]))
	de = d + base.I32_trunc_sat_f64_u(fw)
	base.MemoryCopy(m, de+b4, de+b<<3, dd)
aZ:
	*(*int32)(unsafe.Add(a, _consts[75])) = Y + l0 + dc
	df = ai + l0
	if ai < 2 {
		goto a0
	}
	fj = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	fx = *(*float64)(unsafe.Add(a, _consts[76]))
	a6 = base.I32_trunc_sat_f64_u(fx)
	dg = a5 + a6
	k = l0 + 1
a1:
	a7 = k << 3
	dh = dg + a7
	fk = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if k <= l0 {
		a8 = a7
		goto r
	}
	A = a7
	dj = k + -1
a2:
	dk = dg + A
	dl = *(*int32)(unsafe.Add(a, uint32(dk+-8)))
	if dl <= di {
		a8 = A
		goto r
	}
	dm = a6 + A
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto a3
	}
	do = dn
a4:
	dp = a5 + do
	fl = *(*int32)(unsafe.Add(a, uint32(dk+-4)))
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(dp))) = dl
	dq = A + -8
	dr = dj + -1
	if l0 <= dr {
		A = dq
		dj = dr
		goto a2
	}
	a8 = dq
r:
	ds = a8 + a6
	dt = 2147483647
	if uint32(ds) < uint32(dt) {
		goto a5
	}
	du = dt
a6:
	dv = a5 + du
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(dv))) = di
	dw = k + 1
	if dw < k {
		goto a7
	}
	a9 = dw
a8:
	if a9 < df {
		k = a9
		goto a1
	}
a0:
	if ai < 1 {
		bc = l0
		goto a9
	}
	fm = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	fy = *(*float64)(unsafe.Add(a, _consts[76]))
	ak = base.I32_trunc_sat_f64_u(fy)
	dx = aj + ak
	al = aj + (ak + l0<<3)
	l = l0
	dy = l0
ba:
	ba = l << 3
	bb = *(*int32)(unsafe.Add(a, uint32(al+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if l <= l0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dx+ba+-4)))
	if dA+1 < dz {
		goto s
	}
	if bb <= dA {
		am = l
		goto t
	}
	dB = ba + -8
	fn = *(*int32)(unsafe.Add(a, uint32(dx+dB)))
	dC = dB + ak
	dD = 2147483647
	if uint32(dC) < uint32(dD) {
		goto bb
	}
	dE = dD
bc:
	dF = aj + dE
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(dF))) = fn
	am = l
t:
	dK = dy + 1
	if dK < df {
		al = al + 8
		l = am
		dy = dK
		goto ba
	}
	bc = am
a9:
	*(*int32)(unsafe.Add(a, _consts[75])) = bc
	m.G0 = c + 16
	return bc - l0
E:
	bv = 35130000
	goto F
G:
	at = bw
	goto H
I:
	by = 35132236
	goto J
O:
	ax = aw
	goto P
e:
	n = base.F64_convert_i32_s(ay)
	I = base.I64_reinterpret_f64(an)
	bd = I << 1
	if bd == 0 {
		goto u
	}
	if base.F64_ne(an, an) != 0 {
		goto u
	}
	p = base.I64_reinterpret_f64(n)
	bA = 2047
	P = base.I32_wrap_i64(int64(uint64(p)>>52)) & bA
	if P != bA {
		goto bd
	}
u:
	dL = base.F64_mul(n, an)
	C = base.F64_div(dL, dL)
a:
	e = C
	goto Q
bd:
	dZ = p << 1
	if uint64(bd) < uint64(dZ) {
		goto be
	}
	if dZ == bd {
		goto bf
	}
	dM = n
bg:
	C = dM
	goto a
be:
	az = base.I32_wrap_i64(int64(uint64(I)>>52)) & 2047
	if P != 0 {
		goto bh
	}
	bB = 0
	d0 = p << 12
	if d0 < 0 {
		Q = bB
		goto bi
	}
	d1 = d0
	bC = bB
bj:
	bD = bC + -1
	d2 = d1 << 1
	if -1 < d2 {
		d1 = d2
		bC = bD
		goto bj
	}
	Q = bD
bi:
	d3 = p << (uint(base.I64_extend_i32_u(1-Q)) % 64)
	if az != 0 {
		d5 = d3
		bE = Q
		goto v
	}
	d6 = d3
	bF = Q
bk:
	d7 = I << 12
	if 0 <= d7 {
		goto bl
	}
	aA = 0
bm:
	be = I << (uint(base.I64_extend_i32_u(1-aA)) % 64)
	bf = d6
	R = bF
	S = aA
bn:
	if R <= S {
		bi = bf
		aB = R
		goto w
	}
	bg = bf
	bI = R
bo:
	bh = bg - be
	if bh <= -1 {
		ea = bg
		goto x
	}
	if bh != 0 {
		ea = bh
		goto x
	}
	C = base.F64_mul(n, float64(0))
	goto a
bf:
	dM = base.F64_mul(n, float64(0))
	goto bg
v:
	be = I&4503599627370495 | 4503599627370496
	bf = d5
	R = bE
	S = az
	goto bn
bh:
	d4 = p&4503599627370495 | 4503599627370496
	if az == 0 {
		d6 = d4
		bF = P
		goto bk
	}
	d5 = d4
	bE = P
	goto v
bl:
	d8 = d7
	bG = 0
bp:
	bH = bG + -1
	d9 = d8 << 1
	if -1 < d9 {
		d8 = d9
		bG = bH
		goto bp
	}
	aA = bH
	goto bm
w:
	bj = bi - be
	if bj <= -1 {
		ar = bi
		goto y
	}
	if bj != 0 {
		ar = bj
		goto y
	}
	C = base.F64_mul(n, float64(0))
	goto a
bq:
	bi = eb
	aB = S
	goto w
x:
	eb = ea << 1
	bJ = bI + -1
	if S < bJ {
		bg = eb
		bI = bJ
		goto bo
	}
	goto bq
y:
	if 4503599627370495 < uint64(ar) {
		bl = ar
		T = aB
		goto br
	}
	bk = ar
	bK = aB
bs:
	bL = bK + -1
	ec = bk << 1
	if uint64(bk) < 2251799813685248 {
		bk = ec
		bK = bL
		goto bs
	}
	bl = ec
	T = bL
br:
	if T <= 0 {
		goto bt
	}
	ed = bl + -4503599627370496 | base.I64_extend_i32_u(T)<<52
bu:
	C = base.F64_reinterpret_i64(ed | p&int64(-9223372036854775807-1))
	goto a
bt:
	ed = int64(uint64(bl) >> (uint(base.I64_extend_i32_u(1-T)) % 64))
	goto bu
R:
	aC = av
	goto S
f:
	if base.F64_lt(e, float64(0)) != 0 {
		goto bv
	}
	bM = 2147483647
bw:
	if base.F64_ne(e, e) != 0 {
		goto bx
	}
	bN = bM
by:
	fq = *(*float64)(unsafe.Add(a, _consts[76]))
	aD = bN
	dN = fq
	goto T
bv:
	bM = -2147483648
	goto bw
bx:
	bN = 0
	goto by
U:
	bO = g - aD
	goto V
g:
	eE = Fn10005(m, D)
	a = m.M
	bR = eE
	goto aa
Y:
	D = base.F64_convert_i32_s(aF)
	goto Z
ac:
	bW = bU
	goto ad
ae:
	aG = 2147483647
	goto af
ag:
	aH = 2147483647
	goto ah
i:
	eQ = Fn10005(m, E)
	a = m.M
	b6 = eQ
	goto al
aj:
	E = base.F64_convert_i32_s(aI)
	goto ak
ar:
	ck = ci
	goto as
at:
	cq = co
	goto au
av:
	aO = 2147483647
	goto aw
l:
	cC = aP + V
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bz
	}
	cE = cD
bA:
	cF = U + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(cF))) = cv
	X = i + 1
	goto m
az:
	cA = cy
	goto aA
bz:
	cE = cC
	goto bA
aF:
	aV = aU
	goto aG
n:
	o = base.F64_convert_i32_s(aW)
	J = base.I64_reinterpret_f64(ap)
	bm = J << 1
	if bm == 0 {
		goto z
	}
	if base.F64_ne(ap, ap) != 0 {
		goto z
	}
	q = base.I64_reinterpret_f64(o)
	cK = 2047
	ac = base.I32_wrap_i64(int64(uint64(q)>>52)) & cK
	if ac != cK {
		goto bB
	}
z:
	dT = base.F64_mul(o, ap)
	G = base.F64_div(dT, dT)
b:
	f = G
	goto aH
bB:
	eg = q << 1
	if uint64(bm) < uint64(eg) {
		goto bC
	}
	if eg == bm {
		goto bD
	}
	dU = o
bE:
	G = dU
	goto b
bC:
	aX = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if ac != 0 {
		goto bF
	}
	cL = 0
	eh = q << 12
	if eh < 0 {
		ad = cL
		goto bG
	}
	ei = eh
	cM = cL
bH:
	cN = cM + -1
	ej = ei << 1
	if -1 < ej {
		ei = ej
		cM = cN
		goto bH
	}
	ad = cN
bG:
	ek = q << (uint(base.I64_extend_i32_u(1-ad)) % 64)
	if aX != 0 {
		em = ek
		cO = ad
		goto A
	}
	en = ek
	cP = ad
bI:
	eo = J << 12
	if 0 <= eo {
		goto bJ
	}
	aY = 0
bK:
	bn = J << (uint(base.I64_extend_i32_u(1-aY)) % 64)
	bo = en
	ae = cP
	af = aY
bL:
	if ae <= af {
		br = bo
		aZ = ae
		goto B
	}
	bp = bo
	cS = ae
bM:
	bq = bp - bn
	if bq <= -1 {
		er = bp
		goto C
	}
	if bq != 0 {
		er = bq
		goto C
	}
	G = base.F64_mul(o, float64(0))
	goto b
bD:
	dU = base.F64_mul(o, float64(0))
	goto bE
A:
	bn = J&4503599627370495 | 4503599627370496
	bo = em
	ae = cO
	af = aX
	goto bL
bF:
	el = q&4503599627370495 | 4503599627370496
	if aX == 0 {
		en = el
		cP = ac
		goto bI
	}
	em = el
	cO = ac
	goto A
bJ:
	ep = eo
	cQ = 0
bN:
	cR = cQ + -1
	eq = ep << 1
	if -1 < eq {
		ep = eq
		cQ = cR
		goto bN
	}
	aY = cR
	goto bK
B:
	bs = br - bn
	if bs <= -1 {
		as = br
		goto D
	}
	if bs != 0 {
		as = bs
		goto D
	}
	G = base.F64_mul(o, float64(0))
	goto b
bO:
	br = es
	aZ = af
	goto B
C:
	es = er << 1
	cT = cS + -1
	if af < cT {
		bp = es
		cS = cT
		goto bM
	}
	goto bO
D:
	if 4503599627370495 < uint64(as) {
		bu = as
		ag = aZ
		goto bP
	}
	bt = as
	cU = aZ
bQ:
	cV = cU + -1
	et = bt << 1
	if uint64(bt) < 2251799813685248 {
		bt = et
		cU = cV
		goto bQ
	}
	bu = et
	ag = cV
bP:
	if ag <= 0 {
		goto bR
	}
	eu = bu + -4503599627370496 | base.I64_extend_i32_u(ag)<<52
bS:
	G = base.F64_reinterpret_i64(eu | q&int64(-9223372036854775807-1))
	goto b
bR:
	eu = int64(uint64(bu) >> (uint(base.I64_extend_i32_u(1-ag)) % 64))
	goto bS
aI:
	a0 = aT
	goto aJ
o:
	if base.F64_lt(f, float64(0)) != 0 {
		goto bT
	}
	cW = 2147483647
bU:
	if base.F64_ne(f, f) != 0 {
		goto bV
	}
	cX = cW
bW:
	fv = *(*float64)(unsafe.Add(a, _consts[76]))
	a1 = cX
	dV = fv
	goto aK
bT:
	cW = -2147483648
	goto bU
bV:
	cX = 0
	goto bW
aL:
	cY = j - a1
	goto aM
p:
	fa = Fn10005(m, H)
	a = m.M
	c1 = fa
	goto aR
aP:
	H = base.F64_convert_i32_s(a2)
	goto aQ
aT:
	c6 = c4
	goto aU
aV:
	a3 = 2147483647
	goto aW
aX:
	a4 = 2147483647
	goto aY
a3:
	do = dm
	goto a4
a5:
	du = ds
	goto a6
a7:
	a9 = 2147483647
	goto a8
s:
	dG = ba + ak
	dH = 2147483647
	if uint32(dG) < uint32(dH) {
		goto bX
	}
	dI = dH
bY:
	dJ = aj + dI
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dz
	am = l + 1
	goto t
bb:
	dE = dC
	goto bc
bX:
	dI = dG
	goto bY
}
func Fn9764(m *base.Module) {
	a := m.M
	var v, w, b, g, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, i, j, c, K, L, N, O, k, P, l, n, Q, R, S, T int32
	var U int32
	var o, V, W, X, p, Y, Z, aa, q, ab, ac, ad, h, r, ae, af int64
	var ag, ah, ai, aj, ak, al, am, s, t, u, an, ao, ap, aq, ar, as int64
	var at, d, au, av, aw, ax, e, ay, az, aA, aB, f, aC, aD, aE, aF int64
	var aG, aH int64
	var aI float64
	_, _, _, _ = z, H, I, P
	v = 0
	w = m.G0
	b = w - 496
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	x = Fn10113(m, g+138, v)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(x)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	V = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	Fn9733(m, b+464, b+272)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 8
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, _consts[80])) = W
	A = 0
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, _consts[81])) = X
	B = Fn10115(m, 1220120)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[82])) = 72
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(B)
	C = Fn10113(m, g+139, A)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(C)
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Fn9733(m, b+464, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, _consts[84])) = Z
	E = 0
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, _consts[85])) = aa
	F = Fn10113(m, g+140, E)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(F)
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	Fn9733(m, b+464, b+240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 8
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, _consts[86])) = ac
	I = 0
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, _consts[87])) = ad
	J = Fn10115(m, 1233856)
	a = m.M
	h = 72
	*(*int64)(unsafe.Add(a, _consts[88])) = h
	*(*float64)(unsafe.Add(a, _consts[89])) = base.F64_convert_i32_u(J)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 6
	r = 4698060147212156928
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	i = 3
	Fn9120(m, b+432, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = j + base.I32_trunc_sat_f64_u(aI)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4698060215931633664
	K = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4698060250291372032
	L = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(L)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	N = Fn10115(m, 1234112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn9394(m, b+464, b+224, 6347328, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, _consts[90])) = ah
	P = 8
	ai = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, _consts[91])) = ai
	l = 2
	Fn9120(m, b+480, l)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, _consts[92])) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, _consts[93])) = ak
	al = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	s = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = s
	t = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	n = Fn10106(m, k, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+n))) = k
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(n)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ap
	Fn9290(m, b+416, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn9881(m, b+400, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn9870(m, b+384, b+128, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn9870(m, b+368, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9870(m, b+304, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		aG = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, _consts[100])) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, _consts[101])) = aH
		m.G0 = b + 496
		return
	}
a:
	return
}
func Fn17968(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var d, c, a int32
	var e, f int64
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	Fn17969(m, a, l1, l2, l3, l4^int64(-9223372036854775807-1))
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+8))
	f = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	m.G0 = a + c
	return
}
