package p75

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p74"
	"unsafe"
)

func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var I, a, J, K, L, g, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa int32
	var c, h, ab, ac, i, ad, ae, j, k, l, n, af, ag, ah, ai, aj int64
	var ak, al, am, o, p, an, ao, ap, aq, ar, as, q, r, s, t, at int64
	var au, av, aw, u, ax, ay, v, w, az, aA, x, y, z, aB, aC, aD int64
	var aE, d, aF, aG, aH, aI, aJ int64
	var aK, A, B, C, D, E, F, e, G, aL, H, f float64
	I = m.G0
	a = I - 2608
	m.G0 = a
	if 33030144 <= uint32(a+560) {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(J-(a+560)) < 131073 {
		goto c
	}
	Fn1428(m, a+560)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	L = *(*int32)(unsafe.Add(b, _consts[0]))
	g = L + l1
	aK = *(*float64)(unsafe.Add(b, uint32(g)+344))
	h = int64(*(*uint8)(unsafe.Add(b, uint32(g)+352)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = aK
	if h != 6 {
		goto i
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ac
	Fn1928(m, a+448, a+272)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+456))
	if 1 < uint64(i+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+448))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto d
	}
e:
	q = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = r
	s = 4680835953965662208
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	at = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = at
	Fn2465(m, a+512, a+160, a+144, a+128)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	av = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aw
l:
	u = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(u+-1) {
		goto m
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+528))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
b:
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aJ
	Fn3808(m, a+384, a, 88760, 1110320)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a)+392))
	aL = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if aa|base.I32_trunc_sat_f64_u(aL) != 0 {
		goto n
	}
	H = float64(0)
o:
	f = H
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2608
	return
a:
	return
i:
	al = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = am
	Fn3808(m, a+464, a+352, 84024, 1671128)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = o
	p = 4680835953965662208
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	an = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ar
	Fn2470(m, a+528, a+336, a+320, a+304, a+288)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
d:
	j = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	Fn3808(m, a+480, a+240, 84024, 1110104)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	n = 4680835953965662208
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	af = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ak = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aj
	Fn2470(m, a+512, a+224, a+208, a+192, a+176)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
j:
	if i == 0 {
		goto e
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ae
	N = Fn3682(m, a+256)
	b = m.M
	if N == 0 {
		goto e
	}
	goto d
f:
	v = 4680835953965662208
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = w
	az = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	Fn1780(m, a+384, a+96, a+80)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = x
	Fn3808(m, a+496, a+64, 3120, 1110176)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(z+-1) {
		goto p
	}
	E = *(*float64)(unsafe.Add(b, uint32(a)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto h
	}
	goto b
m:
	if u == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ay
	T = Fn3682(m, a+112)
	b = m.M
	if T == 0 {
		goto b
	}
	goto f
h:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aE
	Fn3808(m, a+384, a+32, 91672, 1110248)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	aF = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aF
	if 1 < uint64(d+-1) {
		goto q
	}
	e = float64(0)
	G = *(*float64)(unsafe.Add(b, uint32(a)+512))
	if base.F64_gt(G, e)|base.F64_lt(G, e) != 1 {
		goto b
	}
	f = e
	goto g
p:
	if z == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aC
	W = Fn3682(m, a+48)
	b = m.M
	if W == 0 {
		goto b
	}
	goto h
q:
	if d == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aH
	Y = Fn3682(m, a+16)
	b = m.M
	if Y != 0 {
		f = float64(0)
		goto g
	}
	goto b
n:
	H = float64(1)
	goto o
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, j, h, k, V, W, q, l, r, X, Y, Z, aa int32
	var s, t, u, v, d, ab, ac, ad, w, ae, af, ag, ah, ai, aj, x int32
	var y, z int32
	var f, ak, al, am, an, ao, A, ap, B, C, aq, ar, as, at, D, i int64
	var au, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, E, F, aQ, G, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, H, a1, a2, I, J int64
	var n, K, a3, a4, L, a5, a6, c, N, o, O, g, P, p, Q, R float64
	S = m.G0
	b = S - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+368)) < 131073 {
		goto f
	}
	Fn1428(m, b+368)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	h = j + l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	n = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = base.I64_extend_i32_u(k) & 255
	if 1 < uint32((k+-1)&255) {
		goto j
	}
	K = float64(0)
	if base.F64_gt(n, K)|base.F64_lt(n, K) == 1 {
		goto g
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2432
	return
a:
	return
g:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	Fn3808(m, b+352, b+256, 159216, 1221632)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ao
	A = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	a3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = base.I32_trunc_sat_f64_u(a3)
	l = j + q
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	r = base.I32_wrap_i64(A)
	L = a4
	B = ap
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = C
	if B != C {
		goto l
	}
	if base.F64_gt(L, float64(0)) == 0 {
		goto b
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(l1)
	D = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1088)))
	a5 = *(*float64)(unsafe.Add(a, uint32(h)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a5
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn2465(m, b+320, b+208, b+192, b+176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if ax == 1 {
		s = b + 320
		goto n
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	Fn1524(m, b+2416, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = b + 2416
n:
	a6 = *(*float64)(unsafe.Add(a, uint32(s)))
	c = base.F64_sub(float64(31), a6)
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = c
	if r != 72 {
		goto q
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
r:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ab) <= uint32(d) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ac) <= uint32(d) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ad+d<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = e
d:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	if base.I32_wrap_i64(F) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(q)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	Fn2158(m, b+2416, b+48, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aT
t:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
e:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	Fn2493(m, b+2416, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	if H == 1 {
		x = b + 352
		goto u
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn1524(m, b+2416, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = b + 2416
u:
	g = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
w:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = I
	R = base.F64_convert_i32_s(z & int32(int64(int32(1)<<(uint(u)%32))^int64(int32(-1))))
	*(*float64)(unsafe.Add(a, uint32(l4))) = R
	L = R
	B = I
	goto k
j:
	if k&255 == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	V = Fn3682(m, b+272)
	a = m.M
	if V == 0 {
		goto b
	}
	goto g
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	X = Fn3802(m, b+240, b+224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto b
	}
	goto m
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		t = 0
		goto x
	}
	N = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), N)), c)
	if base.F64_lt(o, float64(0)) != 0 {
		goto y
	}
	O = o
z:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
x:
	u = t
	goto p
y:
	O = base.F64_add(o, N)
	goto z
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = E
	goto d
q:
	if r&-129 != 67 {
		goto A
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	Fn1680(m, b+2416, b+112, b+96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aJ
	goto e
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto B
	}
	v = 0
C:
	d = v
	goto r
B:
	v = -1
	goto C
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn2472(m, b+336, b+80, b+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
s:
	if e&4398046511104 != 0 {
		w = b + 2416
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
A:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn2472(m, b+2416, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	goto e
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		y = 0
		goto D
	}
	P = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), P)), g)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	Q = p
F:
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
D:
	z = y
	goto w
E:
	Q = base.F64_add(p, P)
	goto F
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, C, D, E, c, F, G, H, I, J, K, L, N, j, O int32
	var P, Q, e, k, R, f, S, T, U, V, W, X int32
	var d, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, l, n, ao, ap, aq, ar, as, at, au, av, aw, o, g, ax, ay int64
	var az, aA, aB, p, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, q, aL int64
	var r, s, aM, aN, aO, aP, t, aQ, aR, aS, u int64
	var aT, aU, aV, v, aW, w, x, i, y, z, A, aX, aY float64
	B = m.G0
	b = B - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+480)) < 131073 {
		goto f
	}
	Fn1428(m, b+480)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	c = E + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3872)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	aT = *(*float64)(unsafe.Add(a, uint32(c)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aT
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	Fn3808(m, b+448, b+368, 91784, 1584656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	Fn380(m, b+2528, l1, b+352, b+336, b+320)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == 0 {
		goto h
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn1560(m, b+2528, b+304, 91784, b+288, 1584728, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3888)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	aU = *(*float64)(unsafe.Add(a, uint32(c)+3880))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aU
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	Fn3808(m, b+2528, b+272, 91976, 1584800)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn380(m, b+2528, l1, b+256, b+240, b+224)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	Fn3808(m, b+2528, b+208, 91976, 1584872)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if N != 0 {
		goto i
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	j = base.I32_trunc_sat_f64_u(aV)
	if j != 0 {
		goto j
	}
	v = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = v
	if j == 0 {
		goto l
	}
i:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn3808(m, b+2528, b+192, 91976, 1584944)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	o = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 2
	aW = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(o) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aW) != 0))
l:
	g = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	if 1 < uint64(g+-1) {
		goto m
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+464))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto g
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	if 1 < uint64(h+-1) {
		goto n
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto c
	}
d:
	aY = *(*float64)(unsafe.Add(a, uint32(c)+3896))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aY
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3904)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1560(m, b+2528, b+16, 91976, b, 1585232, 1)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		u = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		m.G0 = b + 2544
		return
	}
a:
	return
h:
	Fn3696(m, 42, 84208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = float64(1)
	goto k
g:
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn3808(m, b+432, b+160, 91976, 1585016)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+3896))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3904)))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = i
	y = *(*float64)(unsafe.Add(a, uint32(b)+432))
	p = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if p != 1 {
		goto o
	}
	f = base.B2i32(e != 1) | base.F64_ne(y, i)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(f)
	goto b
m:
	if g == 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	P = Fn3682(m, b+176)
	a = m.M
	if P == 0 {
		goto b
	}
	goto g
o:
	k = base.I32_wrap_i64(p)
	if k&-129 != 67 {
		goto p
	}
	if e&127 == 67 {
		aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
		aD = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
		aE = *(*int64)(unsafe.Add(a, uint32(b)+2528))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(b)+2536))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
		R = Fn3789(m, b+144, b+128)
		a = m.M
		f = base.B2i32(R == 0)
		goto e
	}
p:
	if k != e {
		f = 1
		goto e
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(y) != base.I32_trunc_sat_f64_u(i))
	goto e
c:
	aJ = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn3808(m, b+2528, b+96, 84800, 1585088)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aX
	q = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn3808(m, b+400, b+80, 84816, 1585160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = 4686701848499847168
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn2465(m, b+2528, b+64, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
n:
	if h == 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	S = Fn3682(m, b+112)
	a = m.M
	if S == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, X, o, i, Y, Z, aa, p, q, r, ab int32
	var ac, ad, ae, af, ag, ah, ai, s, t, u, aj, g, ak, al, v, w int32
	var x, am, h int32
	var c, an, ao, ap, aq, ar, as, y, z, at, au, av, aw, ax, A, ay int64
	var az, aA, aB, aC, B, aD, aE, C, aF, aG, aH, aI, aJ, D, E, aK int64
	var aL, aM, aN, aO, F, aP, aQ, aR, aS, aT, G, H, aU, aV, aW, aX int64
	var aY, I, aZ, a0, a1, a2, a3 int64
	var j, J, d, K, k, L, N, a4, a5, a6, e, O, l, P, f, Q float64
	var n, R float64
	S = m.G0
	b = S - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+512)) < 131073 {
		goto c
	}
	Fn1428(m, b+512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn1560(m, b+2560, b+336, 46744, b+320, 1379960, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	o = X + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto i
	}
	J = float64(0)
	if base.F64_gt(j, J)|base.F64_lt(j, J) != 1 {
		goto b
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	Fn3808(m, b+2560, b+288, 146928, 1380104)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l4))) = N
	if base.I32_wrap_i64(B) != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto l
	}
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn3808(m, b+2560, b+272, 46744, 1380176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l4))) = a4
	if C != 1 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF != 1 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(a5, a6) != 0 {
		goto e
	}
	g = l4
f:
	aS = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	h = b + 496
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 2576
	return
a:
	return
h:
	Fn3696(m, 42, 84208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	z = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn1778(m, b+480, b+64, b+48, -1554927784)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if av == 1 {
		p = b + 480
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn1524(m, b+2560, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = b + 2560
m:
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
o:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(r | 1048576)
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1560(m, b+496, b+16, 48576, b, 1380032, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = l3
	goto g
i:
	if i&255 == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Y = Fn3682(m, b+304)
	a = m.M
	if Y != 0 {
		goto j
	}
	goto b
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto p
	}
	K = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto q
	}
	L = k
r:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
p:
	r = q
	goto o
q:
	L = base.F64_add(k, K)
	goto r
l:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn1778(m, b+464, b+144, b+128, -1554927784)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aW == 1 {
		v = b + 464
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn1524(m, b+352, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = b + 352
s:
	f = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(x | 134217730)
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1560(m, b+2560, b+96, 48576, b+80, 1380320, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = l3
	goto g
e:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	E = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn1778(m, b+464, b+224, b+208, -1554927784)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aM == 1 {
		s = b + 464
		goto v
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn1524(m, b+2560, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = b + 2560
v:
	e = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(u | 2)
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn1560(m, b+480, b+176, 48576, b+160, 1380248, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = l3
	goto f
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	af = Fn3802(m, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		g = l4
		goto f
	}
	goto e
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto y
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto z
	}
	P = l
A:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
y:
	u = t
	goto x
z:
	P = base.F64_add(l, O)
	goto A
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto B
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto C
	}
	R = n
D:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
B:
	x = w
	goto u
C:
	R = base.F64_add(n, Q)
	goto D
}
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, y, z, f, e, A, c, B, C, D, g, E, F int32
	var G, h, H, I, J, i, K, L, N, j, O, P, Q, R, S, T int32
	var d, k, U, V, W, X, Y, Z, aa, ab, ac, ad, l, ae, af, n int64
	var o, ag, ah, p, q, ai, aj, r, s, ak, al, t, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, u int64
	var aM, aN float64
	v = m.G0
	b = v - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+512)) < 131073 {
		goto e
	}
	Fn1428(m, b+512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if k != 7 {
		goto f
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aM) != 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn3808(m, b+480, b+48, 149856, 1175912)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn2465(m, b+448, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2560
	return
b:
	return
f:
	f = base.I32_wrap_i64(k)
	switch f {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 33:
		goto o
	case 67:
		goto h
	default:
	}
	if f == 195 {
		goto h
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if e|128 != 195 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	c = A + base.I32_trunc_sat_f64_u(aN)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B + -6 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
a:
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	Fn428(m, b+448, b, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	Fn3808(m, b+480, b+128, 138280, 1176344)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	Fn2470(m, b+448, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4658498825491578880
	goto c
o:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	Fn1897(m, b+496, b+368)
	a = m.M
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680518744861048832
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4673067354559610880
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4647925921678884864
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4680517645349421056
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4641803840935428096
	goto c
d:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn3808(m, b+464, b+224, 149856, 1175984)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	Fn2465(m, b+448, b+208, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto g
q:
	if e != 195 {
		goto t
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = L
u:
	if j != 98 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	t = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	O = Fn3789(m, b+352, b+336)
	a = m.M
	if O == 0 {
		goto a
	}
	goto d
p:
	if e != 195 {
		goto v
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = I
w:
	if i != 115 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	r = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	K = Fn3789(m, b+320, b+304)
	a = m.M
	if K != 0 {
		goto d
	}
	goto a
r:
	if e != 195 {
		goto x
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = F
y:
	if h != 102 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	p = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	H = Fn3789(m, b+288, b+272)
	a = m.M
	if H == 0 {
		goto a
	}
	goto d
s:
	if e != 195 {
		goto z
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = C
A:
	if g != 117 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	n = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	E = Fn3789(m, b+256, b+240)
	a = m.M
	if E == 0 {
		goto a
	}
	goto d
z:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = D
	goto A
x:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = G
	goto y
v:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = J
	goto w
t:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = N
	goto u
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b, w, x, y, z, f, e, A, c, B, C, D, g, E, F int32
	var G, h, H, I, J, i, K, L, N, j, O, P, Q, R, S, T int32
	var d, k, U, V, W, X, Y, Z, aa, ab, ac, ad, l, ae, af, n int64
	var o, ag, ah, p, q, ai, aj, r, s, ak, al, t, am, an, ao, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, u int64
	var aO, aP float64
	v = m.G0
	b = v - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w-(b+528)) < 131073 {
		goto e
	}
	Fn1428(m, b+528)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if k != 7 {
		goto f
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aO) != 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn3808(m, b+496, b+48, 149856, 1226744)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn2465(m, b+464, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2576
	return
b:
	return
f:
	f = base.I32_wrap_i64(k)
	switch f {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 33:
		goto o
	case 67:
		goto h
	default:
	}
	if f == 195 {
		goto h
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if e|128 != 195 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	c = A + base.I32_trunc_sat_f64_u(aP)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B + -6 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
a:
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn428(m, b+464, b, b+176, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn3808(m, b+496, b+144, 160096, 1226888)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn3635(m, b+464, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4658498825491578880
	goto c
o:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	Fn1897(m, b+512, b+384)
	a = m.M
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4680518744861048832
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4673067354559610880
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4647925921678884864
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4680517645349421056
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4641803840935428096
	goto c
d:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	Fn3808(m, b+480, b+240, 149856, 1226816)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn2465(m, b+464, b+224, b+208, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto g
q:
	if e != 195 {
		goto t
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = L
u:
	if j != 98 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	t = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	O = Fn3789(m, b+368, b+352)
	a = m.M
	if O == 0 {
		goto a
	}
	goto d
p:
	if e != 195 {
		goto v
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = I
w:
	if i != 115 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	r = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	K = Fn3789(m, b+336, b+320)
	a = m.M
	if K != 0 {
		goto d
	}
	goto a
r:
	if e != 195 {
		goto x
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = F
y:
	if h != 102 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	p = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	H = Fn3789(m, b+304, b+288)
	a = m.M
	if H == 0 {
		goto a
	}
	goto d
s:
	if e != 195 {
		goto z
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = C
A:
	if g != 117 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = l
	ae = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	n = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	E = Fn3789(m, b+272, b+256)
	a = m.M
	if E == 0 {
		goto a
	}
	goto d
z:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = D
	goto A
x:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = G
	goto y
v:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = J
	goto w
t:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = N
	goto u
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, g, H, I, d, J, K, L, N, e, O, P int32
	var Q, f, R, S, T, U int32
	var c, h, V, W, i, X, Y, j, k, l, n, Z, aa, ab, ac, o int64
	var p, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, q, r, ap int64
	var aq, ar, as, s, t, at, au, av, aw, ax, ay, az, aA, u, v, aB int64
	var aC, aD, aE, w, x, aF, aG, aH, aI, aJ, aK, aL, aM, y, aN, aO int64
	var aP, aQ int64
	var aR, z, A, aS, aT, aU, B, C float64
	D = m.G0
	b = D - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+640)) < 131073 {
		goto f
	}
	Fn1428(m, b+640)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	g = G + l1
	aR = *(*float64)(unsafe.Add(a, uint32(g)+2168))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2176)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aR
	if h != 9 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	Fn1928(m, b+496, b+256)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(i+-1) {
		goto k
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+496))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto b
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aU) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	v = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn1766(m, b+592, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	aF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn1711(m, b+576, b+64, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn2000(m, l0, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
n:
	y = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(y+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+608))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
p:
	m.G0 = b + 2688
	return
a:
	return
j:
	al = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn3808(m, b+560, b+384, 134320, 1675232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ao
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 6 {
		goto d
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aT) == 0) != 0 {
		goto d
	}
	if e|128 == 195 {
		goto d
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	r = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	Fn1766(m, b+528, b+368, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
q:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn1711(m, b+512, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	Fn2465(m, b+608, b+304, b+288, b+272)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
g:
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	Fn3808(m, b+576, b+224, 134320, 1178576)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto e
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0) != 0 {
		goto e
	}
	if d|128 == 195 {
		goto e
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	n = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Fn1766(m, b+560, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
r:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn1711(m, b+544, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	Fn2465(m, l0, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
k:
	if i == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	H = Fn3682(m, b+240)
	a = m.M
	if H == 0 {
		goto h
	}
	goto g
e:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	goto r
d:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = as
	goto q
b:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684441802348953600
	goto p
o:
	if y == 0 {
		goto i
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	U = Fn3682(m, b)
	a = m.M
	if U == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, t, d, u, v, r, k, X, Y, Z, aa, i, ab int32
	var w, l, x, j, y, n, ac, o, s, ad, z, A, B, ae, af, p int32
	var ag, ah, ai, aj, C, ak, al, D, e, am, an, ao, E, ap, aq, ar int32
	var as, at int32
	var h, au, av, aw, ax, F, G, ay, c, H, I, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, f, aI, aJ, aK, aL, J, K, aM, L, aN, aO, aP int64
	var aQ, q, aR, aS, aT, aU, aV, N, aW, aX, aY, aZ, O int64
	var P, a0, a1, a2, Q, g, a3, R, S, T float64
	U = m.G0
	b = U - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+560)) < 131073 {
		goto f
	}
	Fn1428(m, b+560)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	r = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	X = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(X) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = k + v
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(k)>>4)))) = uint8(Z)
	i = k
j:
	ab = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	l = w + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	x = i + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	base.MemoryFill(m, w+x, int32(0), int32(32))
	j = d + i
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 72
	P = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = P
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if au == 7 {
		goto k
	}
	n = y
l:
	if n == 0 {
		o = t
		goto m
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = ac
m:
	if o == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[9])))
	if int32(uint32(s)>>16) != o {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	z = d + ad
	A = s & 65535
	B = A << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	a1 = *(*float64)(unsafe.Add(a, uint32(z+B+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a1
n:
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = F
	Fn3808(m, b+512, b+272, 145080, 1427984)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	p = d + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ay
	a2 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a2
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = Fn3676(m, ag, 6)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ai + aj
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 198
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Fn508(m, b+352, b+256, l1, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = base.F64_add(base.F64_convert_i32_u(al), float64(-1))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto b
	}
	g = Q
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	a3 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = g
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(g)
q:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(g, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(am) <= uint32(e) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(an) <= uint32(e) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ao+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	aM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	if base.I32_wrap_i64(K) != 0 {
		goto s
	}
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = P
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn2158(m, b+464, b+80, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aP
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	Fn2470(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(N+-1) {
		goto u
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+320))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto e
	}
b:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto v
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
w:
	m.G0 = b + 2608
	return
a:
	return
i:
	aa = Fn3698(m, v, 72)
	a = m.M
	i = aa
	goto j
k:
	n = base.I32_trunc_sat_f64_u(a0)
	goto l
g:
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	Fn1555(m, b+480, b+288, 171672, 1427912)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
p:
	if base.F64_gt(g, float64(0)) != 0 {
		goto x
	}
	D = 0
y:
	e = D
	goto q
x:
	D = -1
	goto y
c:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto d
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn1760(m, b+480, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
r:
	if f&4398046511104 != 0 {
		E = b + 352
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
e:
	T = base.F64_add(g, float64(-1))
	if base.F64_ge(T, float64(0)) != 0 {
		g = T
		goto o
	}
	goto b
u:
	if N == 0 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	as = Fn3682(m, b)
	a = m.M
	if as != 0 {
		goto b
	}
	goto e
v:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto w
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var L, b, N, O, P, k, l, n, g, Q, R, o, p, q, S, T int32
	var U, V, W, X, r, s, Y, Z, aa, ab, h, ac, ad, ae, af, ag int32
	var t, ah int32
	var c, u, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, ax, ay, az, v, w, aA, aB, aC, aD, aE, aF, x, aG, aH, y int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, z, A, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, B, d, aZ, a0, a1, a2, C int64
	var f, D, i, E, a3, a4, a5, e, F, j, G, a6, a7, H, I, J float64
	var K, a8 float64
	L = m.G0
	b = L - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+528)) < 131073 {
		goto f
	}
	Fn1428(m, b+528)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if u == 1 {
		k = l4
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn1524(m, b+400, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = b + 400
g:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
i:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 2
	a3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = base.B2i32(u == 1) & base.F64_eq(a3, base.F64_convert_i32_u(n&335544064))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(g)
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	Fn3808(m, b+496, b+320, 147848, 1338488)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if am != 1 {
		goto j
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = a4
k:
	if g != 0 {
		goto l
	}
	o = 10256
m:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	if o&q != 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	Fn3808(m, b+400, b+288, 158568, 1338560)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ar != 1 {
		goto p
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(a6, float64(0)) != 0 {
		goto c
	}
p:
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	Fn3808(m, b+480, b+272, 146928, 1338632)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if U != 7 {
		goto q
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto b
	}
q:
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	Fn3808(m, b+464, b+256, 146928, 1338704)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	Fn3808(m, b+448, b+240, 145080, 1338776)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Fn3808(m, b+432, b+224, 145080, 1338848)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+448))
	v = *(*int64)(unsafe.Add(a, uint32(b)+440))
	I = *(*float64)(unsafe.Add(a, uint32(b)+432))
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if w != 1 {
		goto r
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(H, I) != 0 {
		goto c
	}
b:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn3808(m, b+400, b+176, 145080, 1338920)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+400))
	x = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l3))) = J
	if base.I32_wrap_i64(x) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto e
	}
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn3808(m, b+400, b+160, 148128, 1338992)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	K = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = K
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	if base.I32_wrap_i64(y) != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(K) == 0 {
		h = l6
		goto t
	}
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	Fn3808(m, b+416, b+144, 158592, 1339064)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = b + 416
t:
	z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	A = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	Fn41(m, b+400, l1, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aY
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = B
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_wrap_i64(B) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto d
	}
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2576
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		l = 0
		goto u
	}
	D = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), D)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto v
	}
	E = i
w:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
u:
	n = l
	goto i
v:
	E = base.F64_add(i, D)
	goto w
j:
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn1524(m, b+400, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	e = a5
	goto k
l:
	o = 10262
	goto m
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto x
	}
	F = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), F)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto y
	}
	G = j
z:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
x:
	q = p
	goto o
y:
	G = base.F64_add(j, F)
	goto z
c:
	if g == 0 {
		goto e
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = Fn3676(m, ad, 6)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	t = af + ag
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 770
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn577(m, b+352, b+48, l1, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
r:
	r = base.I32_wrap_i64(v)
	s = base.I32_wrap_i64(w)
	if s&-129 != 67 {
		goto A
	}
	if r&-129 == 67 {
		goto B
	}
A:
	if s != r {
		goto b
	}
	if base.I32_trunc_sat_f64_u(H) != base.I32_trunc_sat_f64_u(I) {
		goto b
	}
	goto c
B:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	Y = Fn3789(m, b+208, b+192)
	a = m.M
	if Y != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aH, b, aI, aJ, F, G, H, r, l, aK, aL, aM, aN, d, aO, n int32
	var I, J, aP, K, aQ, L, s, aR, aS, N, aT, g, aU, aV, aW, aX int32
	var aY, aZ, O, k, P, a0, a1, Q, a2, R, a3, S, a4, t, T, U int32
	var a5, V, a6, u, W, X, a7, Y, a8, v, Z, aa, a9, ab, ba, w int32
	var ac, ad, bb, ae, bc, x, af, ag, bd, be, bf int32
	var o, ah, p, y, ai, bg, bh, bi, bj, bk, bl, bm, aj, bn, bo, bp int64
	var ak, bq, z, q, al, am, an, ao, A, ap, aq, ar, as, B, at, au int64
	var av, aw, C, ax, ay, az, D, aA, aB, aC, E, br, bs, bt, bu, bv int64
	var bw, aD, c, aE, aF, bx, by int64
	var e, aG, bz, bA, h, bB, i, j, bC, f float64
	aH = m.G0
	b = aH - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aI-(b+400)) < 131073 {
		goto e
	}
	Fn1428(m, b+400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[5]))))
	r = G * 12
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if uint32(aK) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6]))) = l + H
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	aM = 37
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(l)>>4)))) = uint8(aM)
	d = l
s:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aO+d))) = l1
	n = d + 32
	I = 0
t:
	J = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aP + n
	*(*uint8)(unsafe.Add(a, uint32(K+-16))) = uint8(J)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(K+-24))) = ah
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aQ + n
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(L+-8))) = ah
	s = I + 2
	if 2 != s {
		n = n + 32
		I = s
		goto t
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aS + d + s<<4
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(aR)
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aT+d)+4)) = 3
	g = F + d
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = e
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto u
	}
	Fn3725(m, d)
	a = m.M
u:
	aG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aG
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto v
	}
	Fn3725(m, d)
	a = m.M
v:
	bz = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bz
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ai)
	if uint32(base.I32_wrap_i64(ai)) < 3 {
		goto w
	}
	Fn3725(m, d)
	a = m.M
w:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	Fn3808(m, b+384, b+184, 87488, 1204640)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if bi != 1 {
		goto f
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(bA, float64(5)) != 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	Fn602(m, b+384, aV, b+168)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	Fn3808(m, b+368, b+152, 157256, 1205000)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn599(m, b+272, aY, b+136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 37
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(O)
	k = F + O
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))))
	bB = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	i = *(*float64)(unsafe.Add(a, uint32(k)+680))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+688)))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	if y&4294967295 != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto g
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))))
	bC = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	f = bC
	z = bq
x:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	al = p + -1
	if 3 < uint64(al) {
		goto b
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto y
	}
	am = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(am) {
		goto z
	}
	an = am
A:
	A = an
h:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	ap = aj + -1
	if 3 < uint64(ap) {
		goto c
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto B
	}
	aq = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aq) {
		goto C
	}
	ar = aq
D:
	B = ar
i:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	at = ak + -1
	if 3 < uint64(at) {
		goto d
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto E
	}
	au = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(au) {
		goto F
	}
	av = au
G:
	C = av
j:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	switch P + -1 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	D = base.I64_extend_i32_u(P)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
k:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	switch base.I32_wrap_i64(z) + -1 {
	case 0:
		goto K
	default:
	case 3:
		goto L
	}
M:
	E = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
l:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	Fn2514(m, b+272, b+120, b+104, b+88, 5, b+200)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		aD = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
		*(*int64)(unsafe.Add(a, uint32(l0))) = aD
		m.G0 = b + 2448
		return
	}
a:
	return
r:
	aN = Fn3698(m, H, 37)
	a = m.M
	d = aN
	goto s
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	aE = 4684635316395442176
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	Fn1510(m, b+352, b+72, b+56, b+40, b+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn3694(m, b+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = Fn3676(m, a0, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Q + a2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(R))) = a1 + 648
	f = base.F64_convert_i32_u(Q)
	z = 6
	goto x
b:
	A = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto h
y:
	if base.F64_ge(e, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
N:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto m
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto m
	}
	U = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
O:
	A = base.I64_extend_i32_u(U) | -2212217395085312
	goto h
z:
	an = 9221120237041090560
	goto A
m:
	a3 = 0
	S = Fn3676(m, a3, 4)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = S + a4
	ao = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(ao) < 4294967296 {
		goto P
	}
	T = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = T
	U = S
	goto O
P:
	T = 1
	goto Q
c:
	B = aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
B:
	if base.F64_ge(h, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
R:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	X = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
S:
	B = base.I64_extend_i32_u(X) | -2212217395085312
	goto i
C:
	ar = 9221120237041090560
	goto D
n:
	a5 = 0
	V = Fn3676(m, a5, 4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = V + a6
	as = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(h, float64(0))
	if uint64(as) < 4294967296 {
		goto T
	}
	W = 2
U:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	X = V
	goto S
T:
	W = 1
	goto U
d:
	C = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto j
E:
	if base.F64_ge(j, float64(0)) == 0 {
		goto V
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
V:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	aa = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
W:
	C = base.I64_extend_i32_u(aa) | -2212217395085312
	goto j
F:
	av = 9221120237041090560
	goto G
o:
	a7 = 0
	Y = Fn3676(m, a7, 4)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Y + a8
	aw = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(j, float64(0))
	if uint64(aw) < 4294967296 {
		goto X
	}
	Z = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Z
	aa = Y
	goto W
X:
	Z = 1
	goto Y
I:
	if base.F64_ge(i, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto J
	}
Z:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aa:
	D = base.I64_extend_i32_u(ad) | -2212217395085312
	goto k
H:
	ax = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ax) {
		goto ab
	}
	ay = ax
ac:
	D = ay
	goto k
ab:
	ay = 9221120237041090560
	goto ac
p:
	a9 = 0
	ab = Fn3676(m, a9, 4)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ab + ba
	az = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(i, float64(0))
	if uint64(az) < 4294967296 {
		goto ad
	}
	ac = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ac
	ad = ab
	goto aa
ad:
	ac = 1
	goto ae
L:
	if base.F64_ge(f, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto M
	}
af:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto q
	}
	ag = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ag:
	E = base.I64_extend_i32_u(ag) | -2212217395085312
	goto l
K:
	aA = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aA) {
		goto ah
	}
	aB = aA
ai:
	E = aB
	goto l
ah:
	aB = 9221120237041090560
	goto ai
q:
	bb = 0
	ae = Fn3676(m, bb, 4)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ae + bc
	aC = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(x))) = base.F64_lt(f, float64(0))
	if uint64(aC) < 4294967296 {
		goto aj
	}
	af = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = af
	ag = ae
	goto ag
aj:
	af = 1
	goto ak
}
func Fn664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, u, d, g, T, h, o, U, v, w, x, V, W int32
	var y, i, X, j, p, Y, z, A, B, Z, aa, ab, ac, ad, ae, af int32
	var C, D, E, q, k, ag, ah, ai, f, l, F, aj, ak, al, am int32
	var c, an, ao, ap, aq, r, ar, as, at, au, av, aw, ax, ay, az, s int64
	var aA, aB, aC, aD, aE, aF, aG, aH, G, aI, aJ, aK, aL, H, I, J int64
	var aM, aN, K, t, aO, aP, aQ, aR, aS, aT, e, L, aU, aV, aW, aX int64
	var aY, n, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, N, O, ba, P float64
	Q = m.G0
	b = Q - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+448)) < 131073 {
		goto b
	}
	Fn1428(m, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto l
	}
	g = u
m:
	if g == 0 {
		h = u
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = T
n:
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(o)>>16) != h {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	v = d + U
	w = o & 65535
	x = w << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	a4 = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a4
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	if r == 0 {
		goto d
	}
	if r != 7 {
		goto p
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto d
	}
p:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn3808(m, b+416, b+256, 84816, 1470248)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = av
	y = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto q
	}
	i = y
r:
	if i == 0 {
		j = y
		goto s
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = X
s:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	z = d + Y
	A = p & 65535
	B = A << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	a7 = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a7
t:
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	if s == 0 {
		goto f
	}
	if s != 7 {
		goto u
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(a8) == 0 {
		goto f
	}
u:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	Fn3808(m, b+368, b+224, 205672, 1470392)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn3808(m, b+368, b+208, 91744, 1470464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(G+-1) {
		goto v
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+432))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*float64)(unsafe.Add(a, uint32(l0))) = a9
w:
	m.G0 = b + 2496
	return
a:
	return
l:
	g = base.I32_trunc_sat_f64_u(a3)
	goto m
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	Fn1555(m, b+368, b+272, 161200, 1470176)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
f:
	Fn3696(m, 42, 205624)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3696(m, 42, 205624)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i = base.I32_trunc_sat_f64_u(a6)
	goto r
e:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	Fn1555(m, b+368, b+240, 86232, 1470320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto t
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn3808(m, b+400, b+176, 205568, 1470536)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if H == 0 {
		goto x
	}
	if H != 7 {
		goto i
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto i
	}
x:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
j:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn3808(m, b+368, b+128, 205568, 1470608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	C = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	q = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if uint32(ag) <= uint32(k) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = k + E
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(k)>>4)))) = uint8(D)
	f = k
z:
	l = d + f
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn3770(m, f, F, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aW = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn1658(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn2465(m, l0, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	if G == 0 {
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	ac = Fn3682(m, b+192)
	a = m.M
	if ac == 0 {
		goto h
	}
	goto g
i:
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	K = 4686307398703382528
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn1760(m, b+384, b+160, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	P = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = P
	if t == 0 {
		goto j
	}
	if t != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		goto k
	}
	goto j
y:
	ai = Fn3698(m, E, D)
	a = m.M
	f = ai
	goto z
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var J, a, K, L, N, n, d, O, P, Q, R, S, T, o, p, q int32
	var U, V, W, X, Y, r, Z, aa, ab, ac, s, t, u, ad, ae, af int32
	var ag, ah int32
	var v, ai, aj, g, ak, al, w, x, am, an, ao, ap, aq, y, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF, aG, aH int64
	var z, A, aI, aJ, aK, aL, aM, B, aN, aO, aP, C, c, D, E, aQ int64
	var aR int64
	var i, aS, aT, e, F, j, G, aU, k, f, H, l, I float64
	J = m.G0
	a = J - 2672
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto f
	}
	K = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(K-(a+608)) < 131073 {
		goto f
	}
	Fn1428(m, a+608)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = v
	ai = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aj
	Fn3808(m, a+2656, a+368, 89024, 1631888)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	i = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = i
	n = base.I32_trunc_sat_f64_u(i)
	d = base.I32_wrap_i64(g)
	if d != 7 {
		goto g
	}
	if n != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if O != 7 {
		goto h
	}
	aS = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto b
	}
h:
	ak = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = al
	Fn3808(m, a+2656, a+80, 89024, 1631960)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(a)+2664))
	if Q != 7 {
		goto i
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	if base.I32_trunc_sat_f64_u(aT) == 0 {
		goto b
	}
i:
	R = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if R == 0 {
		goto j
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = w
	x = 4676909048187060224
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = x
	am = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	Fn1778(m, a+576, a+64, a+48, -1554927784)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if ao == 1 {
		o = a + 576
		goto k
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aq
	Fn1524(m, a+528, a+32)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = a + 528
k:
	e = *(*float64)(unsafe.Add(b, uint32(o)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
m:
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_s(q | 4194816)
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn1560(m, a+2656, a+16, 48576, a, 1632032, 1)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	m.G0 = a + 2672
	return
a:
	return
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	D = 4686970679092838400
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	Fn1510(m, a+480, a+160, a+144, a+128, a+112)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aR
	Fn3694(m, a+96)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3696(m, 42, 84208)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 84208)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d == 6 {
		goto d
	}
	if d != 33 {
		goto o
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = av
	Fn1897(m, a+512, a+352)
	b = m.M
	aw = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ax
	V = Fn3788(m, a+336, 26696, 8)
	b = m.M
	if V != 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = az
	Fn1897(m, a+496, a+320)
	b = m.M
	aA = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aB
	W = Fn3788(m, a+304, 26712, 6)
	b = m.M
	if W != 0 {
		goto d
	}
	goto e
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto p
	}
	F = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), F)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto q
	}
	G = j
r:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
p:
	q = p
	goto m
q:
	G = base.F64_add(j, F)
	goto r
d:
	X = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if X != 7 {
		goto s
	}
	aU = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto c
	}
s:
	aC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aD
	Fn3808(m, a+2656, a+288, 89024, 1632104)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	h = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = k
	if h != 1 {
		goto t
	}
	if g != 1 {
		goto c
	}
	if base.F64_ne(k, i) != 0 {
		goto c
	}
	goto b
o:
	if uint32(d&-5) < 3 {
		goto e
	}
	if d&-129 == 67 {
		goto e
	}
	goto d
c:
	aa = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aa == 0 {
		goto n
	}
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	A = 4676909048187060224
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = A
	aI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = z
	Fn1778(m, a+576, a+240, a+224, -1554927784)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if aK == 1 {
		s = a + 576
		goto u
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aM
	Fn1524(m, a+528, a+208)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = a + 528
u:
	f = *(*float64)(unsafe.Add(b, uint32(s)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
w:
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = B
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_s(u | 4194816)
	aN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	Fn1560(m, a+2656, a+192, 48576, a+176, 1632176, 1)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	r = base.I32_wrap_i64(h)
	if r&-129 != 67 {
		goto x
	}
	if d&-129 == 67 {
		goto y
	}
x:
	if r != d {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != n {
		goto c
	}
	goto b
y:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aH
	Z = Fn3789(m, a+272, a+256)
	b = m.M
	if Z != 0 {
		goto b
	}
	goto c
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		t = 0
		goto z
	}
	H = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), H)), f)
	if base.F64_lt(l, float64(0)) != 0 {
		goto A
	}
	I = l
B:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
z:
	u = t
	goto w
A:
	I = base.F64_add(l, H)
	goto B
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, Z, aa, f, u, v, n, g, ab, ac, ad, ae, c, af, h int32
	var w, x, ag, y, ah, z, o, ai, aj, A, ak, e, al, am, an, B int32
	var i, C, ao, ap, aq, ar, as, at, D, j, E, au, av, aw, F, k int32
	var G, ax, ay, az, aA, H, aB, I, aC, aD, aE, aF, aG, aH int32
	var d, J, K, aI, aJ, aK, p, aL, aM, q, aN, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, L, aY, aZ, a0, a1, a2, a3, N, a4, a5, a6 int64
	var a7, l, a8, a9, O, P, Q, R, S, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, T int64
	var bj, bk, r, U, s, V, t, W, X, bl float64
	Y = m.G0
	b = Y - 2528
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+464)) < 131073 {
		goto f
	}
	Fn1428(m, b+464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[5]))))
	n = u * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(ab) <= uint32(g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = g + v
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	c = g
j:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = l1
	h = c + 32
	w = 0
k:
	x = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ag + h
	*(*uint8)(unsafe.Add(a, uint32(y+-16))) = uint8(x)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(y+-24))) = J
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ah + h
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(z+-8))) = J
	o = w + 2
	if 2 != o {
		h = h + 32
		w = o
		goto k
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aj + c + o<<4
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(ai)
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak+c)+4)) = 3
	e = f + c
	bj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bj
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto l
	}
	Fn3725(m, c)
	a = m.M
l:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	Fn3808(m, b+432, b+320, 155784, 1307744)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	p = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	bk = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto m
	}
	Fn3725(m, c)
	a = m.M
m:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	Fn3808(m, b+2512, b+304, 100296, 1307816)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	B = f + an
	r = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = r
	U = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if q != 1 {
		goto n
	}
	if i != 1 {
		goto c
	}
	if base.F64_ne(U, r) != 0 {
		goto c
	}
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto o
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	Fn1560(m, b+416, b+256, 174440, b+240, 1307888, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2528
	return
a:
	return
i:
	ae = Fn3698(m, v, 37)
	a = m.M
	c = ae
	goto j
p:
	Fn3696(m, 42, 84208)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	Fn3808(m, b+416, b+224, 100296, 1307960)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	D = f + at
	s = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = s
	V = *(*float64)(unsafe.Add(a, uint32(b)+416))
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if L != 1 {
		goto q
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(V, s) != 0 {
		goto d
	}
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	Fn2476(m, b+2512, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
n:
	C = base.I32_wrap_i64(q)
	if C&-129 != 67 {
		goto r
	}
	if i&127 == 67 {
		goto s
	}
r:
	if C != i {
		goto c
	}
	if base.I32_trunc_sat_f64_u(U) == base.I32_trunc_sat_f64_u(r) {
		goto g
	}
	goto c
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	ao = Fn3789(m, b+288, b+272)
	a = m.M
	if ao == 0 {
		goto c
	}
	goto g
o:
	Fn3696(m, 42, 84208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
	H = Fn3676(m, az, 6)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + aB
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1013
	aC = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aC)
	X = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = X
	Fn3725(m, c)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn3808(m, b+2512, b+128, 134296, 1308176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bl
	Q = 4685234825110487040
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	ba = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	Fn2470(m, b+2512, b+112, b+96, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto p
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	Fn1560(m, b+2512, b+48, 174440, b+32, 1308248, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	Fn3808(m, b+400, b+176, 174456, 1308032)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	F = f + aw
	t = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = base.I64_extend_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = t
	W = *(*float64)(unsafe.Add(a, uint32(b)+400))
	N = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if N != 1 {
		goto t
	}
	if k != 1 {
		goto b
	}
	if base.F64_eq(W, t) != 0 {
		goto e
	}
	goto b
q:
	E = base.I32_wrap_i64(L)
	if E&-129 != 67 {
		goto u
	}
	if j&127 == 67 {
		goto v
	}
u:
	if E != j {
		goto b
	}
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(s) {
		goto d
	}
	goto b
v:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	au = Fn3789(m, b+208, b+192)
	a = m.M
	if au == 0 {
		goto b
	}
	goto d
t:
	G = base.I32_wrap_i64(N)
	if G&-129 != 67 {
		goto w
	}
	if k&127 == 67 {
		goto x
	}
w:
	if G != k {
		goto b
	}
	if base.I32_trunc_sat_f64_u(W) != base.I32_trunc_sat_f64_u(t) {
		goto b
	}
	goto e
x:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a7
	ax = Fn3789(m, b+160, b+144)
	a = m.M
	if ax != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, h, d, H, I, J, K, L, N, j, l, f, n int32
	var k, O, P, Q, o, R, S, T, U, V, W, X, Y int32
	var c, p, q, Z, aa, r, s, ab, ac, ad, ae, af, t, ag, ah, u int64
	var ai, aj, ak, al, am, g, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, v, w, aD, x, aE, aF, aG, y, z, i int64
	var A, aH, aI, aJ, B int64
	var aK, aL, aM, e, C, aN, D, aO float64
	E = m.G0
	b = E - 2512
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+448)) < 131073 {
		goto e
	}
	Fn1428(m, b+448)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	aK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aK
	if p == c {
		goto i
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	r = 4680902474419142656
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	Fn1560(m, b+416, b+256, 89712, b+240, 1668896, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	aL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	aM = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	if s == 0 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn1560(m, b+2496, b+224, 3152, b+208, 1668968, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = float64(0)
k:
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = C
	if t != 72 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(C))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(J)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = e
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if ai != u {
		goto n
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_lt(e, aN) != 0 {
		goto f
	}
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto p
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
q:
	m.G0 = b + 2512
	return
a:
	return
i:
	Fn3696(m, 42, 84208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3696(m, 42, 84208)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	Fn2466(m, b+400, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
f:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = e
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = D
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(j)
	if j != 72 {
		goto r
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_u(e)
s:
	if 2147483646 < uint32(f) {
		goto h
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto h
	}
	n = base.I32_trunc_sat_f64_u(D)
	k = h + n
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(O) <= uint32(f) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(P) <= uint32(f) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+Q+f<<3)))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aD
	if base.I32_wrap_i64(w) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn2158(m, b+336, b+48, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
u:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	aO = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	aH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	Fn2465(m, b+2496, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto k
n:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	L = Fn3802(m, b+176, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto o
	}
	goto f
b:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = v
	goto c
r:
	if j&127 != 67 {
		goto v
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn1680(m, b+2496, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aw
	goto d
g:
	if base.F64_gt(e, float64(0)) != 0 {
		goto w
	}
	l = 0
x:
	f = l
	goto s
w:
	l = -1
	goto x
h:
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn2472(m, b+352, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
t:
	if g&4398046511104 != 0 {
		o = b + 2496
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto c
v:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn2472(m, b+2496, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	goto d
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto q
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, c, h, O, P, p, d, q, Q, R, S, r, e int32
	var s, T, U, t, u, v, l, j, V, W, X, i, k, w, Y, Z int32
	var x, f, y, aa, ab, ac, n, ad, ae, af, ag, z, ah, A, ai int32
	var g, B, aj, ak, al, am, an, ao, ap, aq, C, ar, as, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, D, aF, aG, aH, aI, aJ, E int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, F, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, G, a5, H int64
	var I, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, o, J float64
	K = m.G0
	b = K - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+480)) < 131073 {
		goto c
	}
	Fn1428(m, b+480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = I
	if B != 72 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(I))+12))
	if O == 0 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	Fn3808(m, b+368, b+192, 84400, 1169504)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = al
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = a6
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p = 3
	Fn1512(m, b+400, p)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	d = c + base.I32_trunc_sat_f64_u(a9)
	ba = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ba
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a8
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a7
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if q != 0 {
		goto h
	}
	Q = Fn3776(m, 148416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(Q)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn2021(m, b+368, b+176, 1063880, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn2465(m, b+448, b+144, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	o = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = o
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto j
	}
	J = float64(0)
	if base.F64_gt(o, J)|base.F64_lt(o, J) != 1 {
		goto b
	}
e:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2528
	return
a:
	return
f:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn3808(m, b+416, b+288, 84400, 1673360)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = 3
	Fn1512(m, b+384, x)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = c + base.I32_trunc_sat_f64_u(bh)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bg
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bi
	aT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bf
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if y != 0 {
		goto k
	}
	aa = Fn3776(m, 229240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aa)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	aU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	Fn2021(m, b+432, b+272, 1169576, b+256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	Fn2465(m, b+432, b+240, b+224, b+208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
g:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = 3
	Fn1512(m, b+416, r)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+416))
	e = c + base.I32_trunc_sat_f64_u(bd)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aC)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bc
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bb
	be = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = be
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if s != 0 {
		goto m
	}
	T = Fn3776(m, 148456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(T)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	Fn2021(m, b+368, b+96, 1063952, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	u = 72
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[5]))))
	l = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if uint32(V) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = j + v
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(j)>>4)))) = uint8(u)
	i = j
p:
	k = c + i
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	Fn3770(m, i, w, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(i)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn1775(m, b+448, b+48, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
h:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto i
m:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(s)
	goto n
o:
	X = Fn3698(m, v, u)
	a = m.M
	i = X
	goto p
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto l
b:
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = 4607182418800017408
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	z = Fn3676(m, af, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z + ah
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 996
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(z)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn828(m, b+368, l1, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
j:
	if n&255 == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	ad = Fn3682(m, b+16)
	a = m.M
	if ad != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, l, q, r, n, h, ai, aj, ak, al int32
	var f, am, s, i, t, an, g, o, ao, c, u, ap, v, p, aq, ar int32
	var as, at, au, av, aw, ax, j, w, x, y, ay, az, z, aA, A, B int32
	var aB, aC, aD, k, aE, aF, C, aG, aH, aI, aJ, aK int32
	var e, D, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT, F, d, G, H int64
	var I, J, aU, aV, aW, aX, K, aY, aZ, a0, a1, a2, L, N, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, O, P, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, Q, bp, bq, br, R, S, bs, bt, bu, bv int64
	var bw, bx int64
	var T, U, V, by, bz, W, X, bA, Y, Z, aa, ab, bB float64
	ac = m.G0
	b = ac - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+560)) < 131073 {
		goto g
	}
	Fn1428(m, b+560)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(D+-1) {
		goto m
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto h
	}
i:
	Fn3696(m, 42, 205696)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	Fn1882(m, b+544, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[5]))))
	n = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if uint32(ai) <= uint32(h) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6]))) = h + r
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = 72
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(h)>>4)))) = uint8(ak)
	f = h
o:
	am = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	i = s + f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	t = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	base.MemoryFill(m, s+t, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(l+f))) = 0
	V = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = V
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	Fn1679(m, b+480, b+336, b+320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	g = b + 464
	o = b + 304
	ao = m.G0
	c = ao - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if u == 6 {
		goto p
	}
	if u != 33 {
		goto q
	}
	ap = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(o)))
	p = v + base.I32_trunc_sat_f64_u(by)
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq == ap {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar != 0 {
		goto s
	}
r:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
f:
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	Fn1892(m, g, c)
	a = m.M
j:
	m.G0 = c + 48
	J = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(J+-1) {
		goto t
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+464))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto k
	}
l:
	Fn3696(m, 42, 205408)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if D == 0 {
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	af = Fn3682(m, b+368)
	a = m.M
	if af == 0 {
		goto i
	}
	goto h
n:
	al = Fn3698(m, r, 72)
	a = m.M
	f = al
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(bz))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[36]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(av)>>4) & 1)
	goto j
q:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto j
s:
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(v+as)))
	if d == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
		goto f
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto f
	}
	if d&4398046511104 != 0 {
		Fn3677(m, c+32, d)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = V
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn3641(m, b+528, b+272, b+256, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+528))
	w = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bA) != w) == w {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+528))
	N = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if N != 1 {
		goto u
	}
	if L != 1 {
		goto c
	}
	if base.F64_ne(Z, Y) != 0 {
		goto c
	}
b:
	Fn1512(m, b+480, 2)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bo
	bB = *(*float64)(unsafe.Add(a, uint32(b)+544))
	k = l + base.I32_trunc_sat_f64_u(bB)
	aE = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 0
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	if C != 0 {
		goto v
	}
	aG = Fn3776(m, 205752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(aG)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	Fn2021(m, b+480, b+64, 1080080, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
w:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	S = 4684778802662866944
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn1875(m, b+480, b+32, b+16, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 2608
	return
t:
	if J == 0 {
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	aw = Fn3682(m, b+288)
	a = m.M
	if aw == 0 {
		goto l
	}
	goto k
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn3808(m, b+512, b+176, 376, 1469888)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	z = j + -6
	if 27 < uint32(z) {
		goto d
	}
	if int32(1)<<(uint(z)%32)&134217731 == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	Fn1712(m, b+432, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+432))
	O = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+512))
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if P != 1 {
		goto x
	}
	if O != 1 {
		goto e
	}
	if base.F64_eq(aa, ab) != 0 {
		goto d
	}
e:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bm
	goto b
u:
	x = base.I32_wrap_i64(L)
	y = base.I32_wrap_i64(N)
	if y&-129 != 67 {
		goto y
	}
	if x&-129 == 67 {
		goto z
	}
y:
	if y != x {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Z) != base.I32_trunc_sat_f64_u(Y) {
		goto c
	}
	goto b
z:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	ay = Fn3789(m, b+208, b+192)
	a = m.M
	if ay != 0 {
		goto b
	}
	goto c
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	Fn1712(m, b+416, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn1772(m, b+480, b+96, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
x:
	A = base.I32_wrap_i64(O)
	B = base.I32_wrap_i64(P)
	if B&-129 != 67 {
		goto A
	}
	if A&-129 == 67 {
		goto B
	}
A:
	if B != A {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aa) == base.I32_trunc_sat_f64_u(ab) {
		goto d
	}
	goto e
B:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	aB = Fn3789(m, b+144, b+128)
	a = m.M
	if aB == 0 {
		goto e
	}
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(C)
	goto w
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, n, c, f, N, g, j, O, o, p, q, P, Q int32
	var R, S, T, U, V, r, W, X, s, Y, t, k, u, e, Z, h int32
	var l, aa, v, w, x, y, ab, ac, ad, ae int32
	var d, af, ag, ah, ai, i, aj, ak, al, am, an, z, ao, ap, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, A, B, aC, aD, C, aE int64
	var aF, aG, aH, aI, aJ, aK, D int64
	var aL, aM, E, F, G, H, I, aN float64
	J = m.G0
	b = J - 2384
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+304)) < 131073 {
		goto d
	}
	Fn1428(m, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if af == 7 {
		goto l
	}
	f = n
m:
	if f == 0 {
		g = n
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = N
n:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[38])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	o = c + O
	p = j & 65535
	q = p << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ag
	aM = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = aM
o:
	i = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	if 1 < uint64(i+-1) {
		goto p
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+288))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto f
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto q
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
r:
	m.G0 = b + 2384
	return
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(aL)
	goto m
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	Fn1555(m, b+2368, b+208, 134520, 1137536)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
s:
	Fn3696(m, 42, 84208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3696(m, 42, 84208)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn3808(m, b+272, b+176, 134664, 1137608)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(z+-1) {
		goto u
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+272))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn3808(m, b+256, b+96, 134688, 1137752)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch r {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 33:
		goto B
	case 67:
		goto i
	default:
	}
	if r == 195 {
		goto i
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4673071752606121984
b:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	W = Fn3788(m, b+64, 134648, 7)
	a = m.M
	if W != 0 {
		goto j
	}
	if base.I32_wrap_i64(i) == 0 {
		goto t
	}
	A = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn1560(m, b+2368, b+48, 134688, b+32, 1137824, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	C = 37
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l1)
	s = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(s)
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y == 0 {
		goto s
	}
	t = c + s
	I = *(*float64)(unsafe.Add(a, uint32(t)+2280))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(k) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = I
	u = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aE == 7 {
		goto C
	}
	e = u
D:
	if e == 0 {
		h = u
		goto E
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = Z
E:
	if h == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(l)>>16) != h {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + aa
	w = l & 65535
	x = 3
	y = w << (uint(x) % 32)
	*(*float64)(unsafe.Add(a, uint32(v+y+l&65528)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(k)
	if uint32(k&255) < uint32(x) {
		goto c
	}
	Fn3725(m, e)
	a = m.M
	goto c
p:
	if i == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Q = Fn3682(m, b+192)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto f
g:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn3808(m, b+256, b+144, 134664, 1137680)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn2476(m, b+2368, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
u:
	if z == 0 {
		goto h
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	S = Fn3682(m, b+160)
	a = m.M
	if S == 0 {
		goto h
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4658498825491578880
	goto b
B:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn1897(m, b+240, b+80)
	a = m.M
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680518744861048832
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4673067354559610880
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4647925921678884864
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4680517645349421056
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4641803840935428096
	goto b
C:
	e = base.I32_trunc_sat_f64_u(aN)
	goto D
k:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn1560(m, b+2368, b+16, 134600, b, 1137896, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
q:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto r
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, u, v, ab, ac, ad, w, x, ae, af, y, j, k, e, z int32
	var ag, ah, A, ai, B, aj, C, D, E, f, d, l, ak, al, F, am int32
	var an, ao, G, g, ap, H, aq, ar, as, at, au, av, n, o, p, aw int32
	var ax, ay, I, az, aA, aB, J, K, q, L, N, aC, r, aD, aE, aF int32
	var c, aG, aH, s, h, O, aI, aJ, P, Q, aK, aL, aM, aN, aO, aP int64
	var aQ, R, aR, aS, aT, S, aU, aV, T, i, aW, aX, aY, aZ, a0, U int64
	var a1, a2, a3, a4, a5, a6, a7, V, W, a8, a9, ba int64
	var t, X, Y, bb, bc, Z, bd, be, bf float64
	_, _, _, _, _ = ad, af, ag, aw, aE
	aa = m.G0
	b = aa - 2672
	m.G0 = b
	u = -1
	v = 0
j:
	if u == 1 {
		E = v
		goto c
	}
	if 33030144 <= uint32(b+608) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+608)) < 131073 {
		goto d
	}
	Fn1428(m, b+608)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	ad = 0
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	x = w + 1
	*(*int32)(unsafe.Add(a, _consts[40])) = x
	ae = *(*int32)(unsafe.Add(a, _consts[41]))
	if w < ae {
		B = x
		goto e
	}
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[40]))
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	if y <= j {
		z = j
		goto k
	}
	k = j
l:
	if k != 0 {
		goto m
	}
	e = 8
n:
	if e < y {
		k = e
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = e
	z = e
k:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	A = Fn1424(m, ah, z*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[42])) = A
	if A != 0 {
		goto o
	}
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = aF + -1
	m.G0 = b + 2672
	return
q:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	goto f
a:
	aB = int32(m.ExcTag)
	a8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aB == 0 {
		goto r
	}
	m.ExcPending = 1
s:
	return
c:
	if E != 0 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	t = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto u
	}
	X = float64(0)
	if base.F64_gt(t, X)|base.F64_lt(t, X) != 1 {
		goto b
	}
g:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	be = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn3808(m, b+576, b+40, 83944, 1086992)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == 0 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	n = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto h
	}
	if o&2147483519 == 67 {
		goto h
	}
	bf = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0) != 0 {
		p = n
		goto v
	}
h:
	p = b + 8
v:
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto f
e:
	aj = *(*int32)(unsafe.Add(a, _consts[42]))
	C = aj + B*164 + -164
	D = b + 316
	if D == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	E = 0
	goto c
o:
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	B = ai
	goto e
m:
	e = k << 1
	goto n
w:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = ax + -1
	V = *(*int64)(unsafe.Add(a, _consts[43]))
	W = *(*int64)(unsafe.Add(a, _consts[44]))
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	I = ay + l1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	Fn3694(m, b+296)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
b:
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	Y = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Y
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	F = f + al
	O = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	bb = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	Fn2465(m, b+528, b+264, b+248, b+232)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	Fn2472(m, b+512, b+216, b+200)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	Fn2472(m, b+496, b+184, b+168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = 2
	Fn1512(m, b+384, G)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Fn1512(m, b+480, G)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+480))
	g = f + base.I32_trunc_sat_f64_u(Z)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bc
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ap)
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if H != 0 {
		goto x
	}
	aq = Fn3776(m, 84064)
	a = m.M
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aq)
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn2021(m, b+352, b+152, 1052360, b+136)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Z
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto z
	}
	Fn3725(m, l1)
	a = m.M
z:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	Fn3808(m, b+464, b+120, 83944, 1052432)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	bd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bd
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn2470(m, b+336, b+104, b+88, b+72, b+56)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto g
u:
	if l&255 == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	ak = Fn3682(m, b+280)
	a = m.M
	if ak != 0 {
		goto g
	}
	goto b
x:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(H)
	goto y
r:
	J = int32(a8)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 316
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if N == 0 {
		goto i
	}
	if L == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if aC == L {
		goto A
	}
	r = 0
B:
	if r != 0 {
		goto C
	}
	Fn21(m, q, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	u = r
	v = K
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	r = N
	goto B
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, am, an, ao, t, ap, aq, u, v, w, ar, x, as, at, au int32
	var y, z, A, av, aw, ax, ay, B, C, D, az, E, F, aA, aB, j int32
	var aC, G, H, aD, I, J, aE, aF, aG int32
	var c, aH, K, L, N, aI, aJ, aK, aL, aM, O, aN, aO, aP, P, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Q, a1, R, a2, k, S int64
	var T, a3, a4, a5, a6, a7, a8, a9, U, ba, bb, bc, V, bd, be, bf int64
	var bg, W int64
	var bh, X, g, Y, n, Z, h, aa, o, ab, bi, bj, l, i, ac, p float64
	var ad, bk, d, ae, q, af, ag, bl, e, ah, r, ai, bm, f, aj, s float64
	var ak float64
	al = m.G0
	b = al - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(am-(b+448)) < 131073 {
		goto b
	}
	Fn1428(m, b+448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4607182418800017408
d:
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if K == 0 {
		goto e
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	N = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	Fn1778(m, b+416, b+256, b+240, -1554927784)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aK == 1 {
		u = b + 416
		goto f
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	Fn1524(m, b+320, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	u = b + 320
f:
	g = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
h:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(w | 4)
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn1560(m, b+352, b+208, 48576, b+192, 1560392, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = K
i:
	x = base.I32_wrap_i64(P)
	if x != 9 {
		goto j
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn1997(m, b+432, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aW == 1 {
		y = b + 432
		goto l
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	Fn1524(m, b+352, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = b + 352
l:
	h = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	if A&16384 == 0 {
		goto o
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn3808(m, b+352, b+128, 87488, 1560536)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Q
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	R = 1
	if Q != R {
		goto p
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(bi, float64(22)) != 0 {
		k = R
		l = float64(5.36870912e+08)
		goto q
	}
p:
	Fn1126(m, b+352, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+352))
	k = a2
	l = bj
q:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l3))) = l
	if x == 0 {
		goto r
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	T = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = T
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn1778(m, b+400, b+112, b+96, -1595575382)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if a5 == 1 {
		B = b + 400
		goto s
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn1524(m, b+320, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	B = b + 320
s:
	i = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
u:
	if k == 1 {
		d = l
		goto v
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn1524(m, b+272, b+64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = bk
v:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
x:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(F | D)
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1560(m, b+352, b+48, 147208, b+32, 1560608, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aB + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	ag = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ag
	if V == 1 {
		e = ag
		goto y
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	Fn1524(m, b+352, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = bl
y:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
A:
	if k == 1 {
		f = l
		goto B
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	Fn1524(m, b+320, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+320))
	f = bm
B:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
D:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = base.F64_convert_i32_s(J | H)
o:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2496
	return
a:
	return
r:
	Fn3696(m, 42, 84208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3696(m, 42, 84208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	bh = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = base.I32_trunc_sat_f64_u(bh)
	if t != 0 {
		goto E
	}
	X = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = X
	if t != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = aH
	goto i
E:
	X = float64(1)
	goto F
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		v = 0
		goto G
	}
	Y = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), Y)), g)
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	Z = n
I:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
G:
	w = v
	goto h
H:
	Z = base.F64_add(n, Y)
	goto I
j:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn3808(m, b+352, b+176, 48576, 1560464)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	goto k
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		z = 0
		goto J
	}
	aa = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aa)), h)
	if base.F64_lt(o, float64(0)) != 0 {
		goto K
	}
	ab = o
L:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
J:
	A = z
	goto n
K:
	ab = base.F64_add(o, aa)
	goto L
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		C = 0
		goto M
	}
	ac = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ac)), i)
	if base.F64_lt(p, float64(0)) != 0 {
		goto N
	}
	ad = p
O:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
M:
	D = C
	goto u
N:
	ad = base.F64_add(p, ac)
	goto O
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		E = 0
		goto P
	}
	ae = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), ae)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto Q
	}
	af = q
R:
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
P:
	F = E
	goto x
Q:
	af = base.F64_add(q, ae)
	goto R
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		G = 0
		goto S
	}
	ah = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ah)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto T
	}
	ai = r
U:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
S:
	H = G
	goto A
T:
	ai = base.F64_add(r, ah)
	goto U
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		I = 0
		goto V
	}
	aj = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aj)), f)
	if base.F64_lt(s, float64(0)) != 0 {
		goto W
	}
	ak = s
X:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
V:
	J = I
	goto D
W:
	ak = base.F64_add(s, aj)
	goto X
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, b, S, T, j, n, h, U, V, W, w, X, Y, Z, aa, x int32
	var ab, ac, ad, ae, af, y, z, A, o, k, ag, ah, ai, e, i, B int32
	var C, aj, ak, p, q, r, al, am int32
	var l, f, an, s, D, ao, ap, E, g, aq, t, F, ar, as, u, at int64
	var au, G, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, d, H, I, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, c, J, K, a1, a2 int64
	var a3, a4, L, a5, N, a6, O, a7, v, P, Q, a8, a9, ba, bb float64
	R = m.G0
	b = R - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(S-(b+576)) < 131073 {
		goto e
	}
	Fn1428(m, b+576)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(l6)))
	n = base.I32_trunc_sat_f64_u(a3)
	h = j + n
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(U) < 3 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(V) < 3 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+W)+16))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(Y) < 3 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Z) < 3 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aa)+16))
	if g == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto n
	}
	u = 1
	v = base.F64_reinterpret_i64(g)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = v
o:
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(G+-1) {
		goto p
	}
	P = *(*float64)(unsafe.Add(a, uint32(l5)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto i
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	J = 4681327985419091968
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1510(m, b+480, b+64, b+48, b+32, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn3694(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 0
	goto o
j:
	if base.I32_wrap_i64(E) != 0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto f
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(n)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	Fn2158(m, b+528, b+336, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	E = ap
	N = a5
	goto j
m:
	if f&4398046511104 == 0 {
		goto q
	}
	w = b + 528
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+536)))
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	s = an
	L = a4
r:
	if base.I32_wrap_i64(s) != 0 {
		E = s
		N = L
		goto j
	}
	goto d
q:
	s = int64(uint64(f)>>43) & 255
	L = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto r
b:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(n)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	Fn2158(m, b+528, b+320, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	u = as
	v = a7
	goto h
n:
	if g&4398046511104 == 0 {
		goto s
	}
	x = b + 528
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = aq
	O = a6
t:
	if base.I32_wrap_i64(t) != 0 {
		u = t
		v = O
		goto h
	}
	goto b
s:
	t = int64(uint64(g)>>43) & 255
	O = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto t
i:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn3808(m, b+544, b+288, 95904, 1123352)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if az != 1 {
		goto u
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(a8, float64(1)) != 0 {
		goto k
	}
u:
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	Fn3808(m, b+528, b+272, 95904, 1123424)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aC != 1 {
		goto v
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(a9, float64(9)) != 0 {
		goto k
	}
v:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn3808(m, b+528, b+256, 95904, 1123496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if aF != 1 {
		goto c
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ne(ba, float64(11)) != 0 {
		goto c
	}
k:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	z = 72
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[5]))))
	o = y * 12
	k = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(ag) <= uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = k + A
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(k)>>4)))) = uint8(z)
	e = k
x:
	i = j + e
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	Fn3770(m, e, B, b+240)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	Fn3770(m, e, 1, b+224)
	a = m.M
	C = 3
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = -2190227162529792
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn3770(m, e, C, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(e)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	Fn1272(m, b+528, l1, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aS
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto y
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	p = b + 96
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto l
	}
	if q&2147483519 == 67 {
		goto l
	}
	bb = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0) != 0 {
		r = p
		goto z
	}
l:
	r = b + 80
z:
	aX = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
A:
	m.G0 = b + 2624
	return
p:
	if G == 0 {
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ac = Fn3682(m, b+304)
	a = m.M
	if ac == 0 {
		goto c
	}
	goto i
w:
	ai = Fn3698(m, A, z)
	a = m.M
	e = ai
	goto x
y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto A
}
func Fn1527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, x, H, af, ag, y, ah, ai, aj, ak, al, g, I, J, am, an int64
	var z, K, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, L, N, aF, aG, aH, aI int64
	var aJ, b, A, aK, aL, aM, aN, n, o, O, aO, p, q, h, P, Q int32
	var i, B, R, S, C, T, U, V, D, r, W, aP, s, t, j, X int32
	var Y, k, E, Z, aa, F, ab, ac, ad, G, aQ, aR int32
	var aS, ae, aT, u, aU, v, e, c, aV, w, f, d float64
	l = 0
	aJ = m.G0
	b = aJ - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A&-129 == 67 {
		goto d
	}
	if A < 6 {
		goto d
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aS) == 0) != 0 {
		goto d
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	H = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	Fn1778(m, b+240, b+160, b+144, -2059810993)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if base.I32_wrap_i64(y) != 0 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		g = x
		u = float64(47992)
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	if y&4294967167 != 67 {
		goto q
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
r:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+272))
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	g = al
	u = aT
p:
	I = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn1778(m, b+288, b+112, b+96, 1841185875)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	if base.I32_wrap_i64(z) != 0 {
		goto g
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(aU) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
s:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + base.I32_trunc_sat_f64_u(u)
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O != -1 {
		D = O
		goto h
	}
	v = float64(0)
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(n+(aO-p)+-4)))
	if q < 0 {
		c = v
		goto b
	}
	h = base.I32_wrap_i64(g)
	if 83 <= h {
		goto t
	}
	i = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < B {
		goto u
	}
	if q < p {
		c = v
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(i)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_s(e)
v:
	if C < 0 {
		c = v
		goto b
	}
	T = C
w:
	c = base.F64_convert_i32_u(T)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	D = base.I32_trunc_sat_f64_s(c)
h:
	if D != 0 {
		goto x
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
k:
	m.G0 = b + 304
	return
d:
	Fn3696(m, 42, 48784)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn1507(m, b+272, b+128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto r
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if ao&4294967167 != 67 {
		goto y
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
z:
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	goto s
y:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn1507(m, b+288, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto z
t:
	if !(85 <= uint32(h)) {
		i = 2
		goto e
	}
	if !(87 <= uint32(h)) {
		i = 4
		goto e
	}
	if h == 90 {
		goto A
	}
	P = 8
B:
	if h == 89 {
		goto C
	}
	Q = P
D:
	i = Q
	goto e
A:
	P = 4
	goto B
C:
	Q = 2
	goto D
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	R = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	S = R
H:
	C = S
	goto v
u:
	if B*i+p <= q {
		T = B
		goto w
	}
	c = v
	goto b
E:
	R = -2147483648
	goto F
G:
	S = 0
	goto H
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto I
	}
	U = 2147483647
J:
	if base.F64_ne(c, c) != 0 {
		goto K
	}
	V = U
L:
	D = V
	goto h
I:
	U = -2147483648
	goto J
K:
	V = 0
	goto L
x:
	aV = *(*float64)(unsafe.Add(a, uint32(b)+224))
	r = n + base.I32_trunc_sat_f64_u(aV)
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W != -1 {
		G = W
		goto l
	}
	w = float64(0)
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(n+(aP-s)+-4)))
	if t < 0 {
		d = w
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if 83 <= j {
		goto M
	}
	k = 1
f:
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < E {
		goto N
	}
	if t < s {
		d = w
		goto c
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(k)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto m
	}
	F = base.I32_trunc_sat_f64_s(f)
O:
	if F < 0 {
		d = w
		goto c
	}
	ab = F
P:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto n
	}
	G = base.I32_trunc_sat_f64_s(d)
l:
	if G != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto k
M:
	if !(85 <= uint32(j)) {
		k = 2
		goto f
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto f
	}
	if j == 90 {
		goto R
	}
	X = 8
S:
	if j == 89 {
		goto T
	}
	Y = X
U:
	k = Y
	goto f
R:
	X = 4
	goto S
T:
	Y = 2
	goto U
m:
	if base.F64_lt(f, float64(0)) != 0 {
		goto V
	}
	Z = 2147483647
W:
	if base.F64_ne(f, f) != 0 {
		goto X
	}
	aa = Z
Y:
	F = aa
	goto O
N:
	if E*k+s <= t {
		ab = E
		goto P
	}
	d = w
	goto c
V:
	Z = -2147483648
	goto W
X:
	aa = 0
	goto Y
n:
	if base.F64_lt(d, float64(0)) != 0 {
		goto Z
	}
	ac = 2147483647
aa:
	if base.F64_ne(d, d) != 0 {
		goto ab
	}
	ad = ac
ac:
	G = ad
	goto l
Z:
	ac = -2147483648
	goto aa
ab:
	ad = 0
	goto ac
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4676945332070776832
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	if g&4294967167 == 67 {
		goto ad
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn1507(m, b+288, b+64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
ad:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	Fn1710(m, b+288, b+48, b+32)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn3800(m, b+208, b+16, b)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto k
}
func Fn1552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ab, b, e, l, n, d, o, p, ac, ad, ae, af, ag, ah, q int32
	var h, r, s, t, u, i, v, w, x, ai, aj, ak, al, am, an, ao int32
	var ap, aq, y, ar, as, at, au, av, c int32
	var g, z, A, B, C, D, E, F, aw, ax, G, ay, az, aA, H, aB int64
	var aC, I, aD, aE, aF, J, K, L, aG, aH, aI, aJ, N, O, aK, aL int64
	var P, Q, aM, aN, aO, aP, aQ, aR, R, S, aS, aT, T, U, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd int64
	var be, bf, V, W, j, X, Y, k, Z, aa float64
	f = 0
	g = 0
	ab = m.G0
	b = ab - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e = base.I32_wrap_i64(z)
	A = 4294967295
	B = z & A
	C = 7
	be = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = base.I32_trunc_sat_f64_u(be)
	n = base.B2i32(e == f) | base.B2i32(B == C)&base.B2i32(l == f)
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_wrap_i64(D)
	E = D & A
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(bf)
	p = base.B2i32(d == f) | base.B2i32(E == C)&base.B2i32(o == f)
	if p != 0 {
		goto i
	}
	if n == 0 {
		goto j
	}
i:
	c = n & p
a:
	m.G0 = b + 496
	return c
j:
	if e != 2 {
		goto k
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(F+-1) {
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto d
	}
	j = float64(1)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = j
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	ad = Fn1552(m, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	c = ad
	goto a
k:
	if d != 2 {
		goto m
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(H+-1) {
		goto n
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto e
	}
	k = float64(1)
g:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	ag = Fn1552(m, b+64, b+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = ag
	goto a
d:
	j = float64(0)
	goto f
l:
	if F == 0 {
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ac = Fn3682(m, b+32)
	a = m.M
	if ac == 0 {
		goto d
	}
	j = float64(1)
	goto f
b:
	return 0
m:
	q = -129
	h = d & q
	r = 67
	s = 5
	J = 7
	t = 0
	u = base.B2i32(h != r) & (base.B2i32(s < d) & (base.B2i32(E != J) | base.B2i32(o != t)))
	i = e & q
	v = base.B2i32(i != r) & (base.B2i32(s < e) & (base.B2i32(B != J) | base.B2i32(l != t)))
	if v != 1 {
		goto h
	}
	if u == 0 {
		goto h
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l0)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if L != 1 {
		goto o
	}
	if K != 1 {
		goto c
	}
	if base.F64_ne(Z, aa) != 0 {
		goto c
	}
	c = 1
	goto a
e:
	k = float64(0)
	goto g
n:
	if H == 0 {
		goto e
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	af = Fn3682(m, b+80)
	a = m.M
	if af == 0 {
		goto e
	}
	k = float64(1)
	goto g
h:
	if v == 0 {
		goto p
	}
	if e != 10 {
		goto q
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	O = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	aK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn1766(m, b+464, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	al = Fn1552(m, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	c = al
	goto a
c:
	c = 0
	goto a
o:
	w = base.I32_wrap_i64(K)
	x = base.I32_wrap_i64(L)
	if x&-129 != 67 {
		goto s
	}
	if w&-129 == 67 {
		goto t
	}
s:
	if x != w {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Z) != base.I32_trunc_sat_f64_u(aa) {
		goto c
	}
	c = 1
	goto a
t:
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	ai = Fn3789(m, b+112, b+96)
	a = m.M
	if ai == 0 {
		goto c
	}
	c = 1
	goto a
p:
	if u == 0 {
		goto u
	}
	if d != 10 {
		goto v
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	S = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = S
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn1766(m, b+448, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
w:
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	ap = Fn1552(m, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = ap
	goto a
q:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Q = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	aM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1766(m, b+464, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto r
u:
	y = 67
	if base.B2i32(i == y)&base.B2i32(h == y) != 0 {
		goto x
	}
	if e != d {
		goto y
	}
x:
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	ar = Fn3806(m, b+336, b+320)
	a = m.M
	c = base.B2i32(ar != 0)
	goto a
v:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = T
	U = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	Fn1766(m, b+448, b+304, b+288)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto w
y:
	if i != 67 {
		goto z
	}
	if d == 1 {
		goto A
	}
	c = 0
	goto a
z:
	if h == 67 {
		goto B
	}
	c = 0
	goto a
A:
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a5
	Fn2236(m, b+432, b+384)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	at = Fn3806(m, b+368, b+352)
	a = m.M
	c = base.B2i32(at != 0)
	goto a
B:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	au = Fn1552(m, b+416, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = au
	goto a
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, r, G, ax, ay, H, s, c, g, I, az, aA, aB, J, aC, aD int64
	var K, L, aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, N, O, P, Q int64
	var aN, z, h, R, aO, aP, aQ, S, aR, aS, aT, aU, i, t int64
	var aV, b, T, U, aW, aX, aY, V, A, j, W, aZ, n, X, f, B int32
	var a0, Y, o, a1, a2, a3, Z, a4, aa, a5, ab, a6, ac, a7, a8, ad int32
	var ae, af, ag, ah, a9, ai, aj, ak, ba, al, am, an, C, u, bb, bc int32
	var bd, be, v, bf, ao, w, ap, aq, p, bg, bh, bi, ar, bj, as, D int32
	var bk int32
	var bl, bm, bn, at, au, k, d, av, E, F, x, l, aw, y float64
	_, _, _ = a0, a7, a8
	e = 0
	aV = m.G0
	b = aV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	T = Fn3803(m, b+224, b+208)
	a = m.M
	if T != 2 {
		V = T
		goto i
	}
	if G == 2 {
		goto b
	}
	if G&4294967167 != 67 {
		goto b
	}
	U = base.I32_trunc_sat_f64_u(bl)
	if U != 0 {
		goto r
	}
	t = r
	y = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 368
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 72
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(bm)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	W = j + A
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aZ != 0 {
		goto s
	}
	t = 1
	y = float64(0)
	goto c
i:
	if V == 0 {
		goto b
	}
	t = r
	y = float64(0)
	goto c
r:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+U)))
	V = base.B2i32(aY == aW)
	goto i
s:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	n = j + A
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(bn)
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = float64(0)
	f = 0
	c = 1
	k = au
	d = au
	B = W
t:
	a0 = base.B2i32(-1 < f)
	if -1 < f {
		o = f
		goto u
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto v
	}
	Y = 0
w:
	o = Y
u:
	if 2147483646 < uint32(o) {
		goto j
	}
	if base.F64_ne(k, base.F64_convert_i32_u(o)) != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) <= uint32(o) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(a2) <= uint32(o) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a3+o<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
y:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	aa = Fn3803(m, b+160, b+144)
	a = m.M
	if aa != 2 {
		ab = aa
		goto z
	}
	if base.B2i32(base.I32_wrap_i64(H) != 2)&base.B2i32(H&4294967167 == 67) == 0 {
		goto k
	}
	if X == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	ab = base.B2i32(a5 == 0)
z:
	if ab == 0 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
B:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	av = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ac = Fn3803(m, b+96, b+80)
	a = m.M
	if ac != 2 {
		ai = ac
		goto l
	}
	a7 = base.B2i32(s&4294967295 == 2)
	if s&4294967295 == 2 {
		goto C
	}
	E = at
D:
	a8 = base.B2i32(base.I32_wrap_i64(q) == 2)
	if base.I32_wrap_i64(q) == 2 {
		goto E
	}
	F = av
F:
	if s&4294967295 == 2 {
		goto G
	}
	N = s
H:
	ad = base.I32_wrap_i64(N)
	if base.I32_wrap_i64(q) == 2 {
		goto I
	}
	O = q
J:
	ae = base.I32_wrap_i64(O)
	if ae&-129 != 67 {
		goto m
	}
	if ad != 1 {
		goto m
	}
	if base.F64_ne(E, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	af = base.I32_trunc_sat_f64_u(F)
	if af != 0 {
		ah = af
		goto n
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aj = Fn3803(m, b+64, b+48)
	a = m.M
	if aj != 2 {
		al = aj
		goto K
	}
	if c&4294967167 != 67 {
		z = c
		x = d
		goto p
	}
	ak = base.I32_trunc_sat_f64_u(d)
	if ak == 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	al = base.B2i32(ba == 0)
K:
	if al == 0 {
		z = c
		x = d
		goto p
	}
L:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[5]))))
	C = am * 12
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(bb) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = u + an
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = 72
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(u)>>4)))) = uint8(bd)
	v = u
N:
	bf = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ao + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	ap = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, ao+ap, int32(0), int32(32))
	z = 72
	x = base.F64_convert_i32_u(v)
p:
	if -1 < f {
		p = f
		goto O
	}
	if base.F64_gt(k, float64(0)) != 0 {
		goto P
	}
	aq = 0
Q:
	p = aq
O:
	if 2147483646 < uint32(p) {
		goto q
	}
	if base.F64_ne(k, base.F64_convert_i32_u(p)) != 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bg) <= uint32(p) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(bh) <= uint32(p) {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+bi+p<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
S:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn3781(m, b+352, base.I32_trunc_sat_f64_u(x), b)
	a = m.M
	i = z
	l = x
a:
	as = f + 1
	if as < f {
		goto T
	}
	D = as
U:
	aw = base.F64_convert_i32_s(D)
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aw, base.F64_convert_i32_u(bk)) != 0 {
		f = D
		c = i
		k = aw
		d = l
		B = n
		goto t
	}
	t = i
	y = l
	goto c
v:
	Y = -1
	goto w
d:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	goto e
j:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = k
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	aB = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn1760(m, b+304, b+192, b+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto h
	}
	goto y
x:
	if g&4398046511104 != 0 {
		Z = b + 352
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
h:
	return
k:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	Fn2172(m, b+256, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto B
l:
	if ai == 0 {
		i = c
		l = d
		goto a
	}
	goto o
C:
	E = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(at))
	goto D
E:
	F = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(av))
	goto F
G:
	N = 1
	goto H
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	ai = base.B2i32(a9 == 0)
	goto l
m:
	if ae != 1 {
		i = c
		l = d
		goto a
	}
	if ad&-129 != 67 {
		i = c
		l = d
		goto a
	}
	if base.F64_ne(F, float64(0)) != 0 {
		i = c
		l = d
		goto a
	}
	ag = base.I32_trunc_sat_f64_u(E)
	if ag == 0 {
		goto o
	}
	ah = ag
	goto n
I:
	O = 1
	goto J
M:
	be = Fn3698(m, an, 72)
	a = m.M
	v = be
	goto N
P:
	aq = -1
	goto Q
f:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	goto g
q:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = k
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn1760(m, b+288, b+32, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	goto S
R:
	if h&4398046511104 != 0 {
		ar = b + 352
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
T:
	D = 2147483647
	goto U
}
func Fn1685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dk, d, b, ay, by, bz, dl, bA, S, dm, T, U, bB, E, bC, bD int32
	var F, az, dn, aA, aB, do, bE, i, V, k, f, bF, dp, bG, bH, bI int32
	var dq, l, G, dr, ds, dt, aC, du, W, aD, n, dv, dw, dx, dy, dz int32
	var aE, dA, dB, dC, dD, bJ, X, aF, o, dE, dF, dG, dH, dI, p, H int32
	var dJ, dK, dL, aG, dM, Y, aH, q, dN, dO, dP, dQ, dR, aI, dS, dT int32
	var dU, dV, I, bK, Z, aa, bL, bM, r, aJ, bN, bO, dW, bP, bQ, dX int32
	var bR, ab, j, bS, aK, aL, s, ac, ad, bT, bU, g, t, J, c, dY int32
	var dZ, e, d0, ae, bV, d1, aM, bW, bX, bY, d2, u, K, d3, d4, d5 int32
	var aN, d6, af, aO, v, d7, d8, d9, ea, eb, aP, ec, ed, ee, ef, bZ int32
	var ag, aQ, w, eg, eh, ei, ej, ek, x, L, el, em, en, aR, eo, ah int32
	var aS, y, ep, eq, er, es, et, aT, eu, ev, ew, ex, N, b0, ai, aj int32
	var b1, b2, aU, b3, ey, b4, b5, b6, b7, ez, z, O, eA, eB, eC, aV int32
	var eD, ak, aW, A, eE, eF, eG, eH, eI, aX, eJ, eK, eL, eM, b8, al int32
	var aY, B, eN, eO, eP, eQ, eR, C, P, eS, eT, eU, aZ, eV, am, a0 int32
	var D, eW, eX, eY, eZ, e0, a1, e1, e2, e3, e4, Q, b9, ca, R, a2 int32
	var cb, cc, a3, a4, cd, an, ce, ao, e5, cf, e6, e7, e8, cg, a5, a6 int32
	var a7, a8, ch, e9, ci, cj, a9, ba, ck, cl, cm, cn, co, bb, bc, bd int32
	var cp, be, cq, ap, bf, fa, fb int32
	var fc, aq, fd, ar, h, fe float64
	var ff, fg, fh, cr, fi, fj, cs, bg, fk, fl, ct, cu, bh, cv, bi, cw int64
	var cx, as, cy, cz, cA, fm, fn, fo, cB, bj, fp, fq, cC, cD, bk, cE int64
	var bl, cF, cG, at, cH, cI, cJ, fr, fs, ft, fu, fv, cK, bm, fw, fx int64
	var cL, cM, bn, cN, bo, cO, cP, au, cQ, cR, cS, fy, fz, fA, cT, bp int64
	var fB, fC, cU, cV, bq, cW, br, cX, cY, av, cZ, c0, c1, fD, fE, fF int64
	var c2, bs, fG, fH, c3, c4, bt, c5, bu, c6, c7, aw, c8, c9, da, fI int64
	var fJ, fK, db, bv, fL, fM, dc, dd, bw, de, bx, df, dg, ax, dh, di int64
	var dj, fN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dA, dD, dK, dS, dV, d4, ec, ef, em, eu, ex, eB, eJ, eM, eT
	_, _ = e1, e4
	dk = m.G0
	d = dk - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(fc)
	by = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	if by != -1 {
		i = by
		goto G
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fg
	bz = d + 16
	aq = float64(0)
	dl = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(bz)))
	S = bA + base.I32_trunc_sat_f64_u(fd)
	dm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bA+(dm-T)+-4)))
	if U < dl {
		h = aq
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < bB {
		aB = bB
		goto p
	}
	fh = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	E = base.I32_wrap_i64(fh)
	if 83 <= E {
		goto H
	}
	F = 1
f:
	az = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if -1 < az {
		goto I
	}
	if U < T {
		h = aq
		goto a
	}
	ar = base.F64_floor(base.F64_div(base.F64_convert_i32_s(U-T), base.F64_convert_i32_u(F)))
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto q
	}
	aA = base.I32_trunc_sat_f64_s(ar)
J:
	if aA < 0 {
		h = aq
		goto a
	}
	aB = aA
p:
	h = base.F64_convert_i32_u(aB)
a:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bE = base.I32_trunc_sat_f64_s(h)
K:
	i = bE
G:
	V = b + l0
	k = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	bF = i + f + 2
	dp = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bF <= dp {
		r = l0
		goto g
	}
	bG = bF << 1
	bH = bG << (uint(k) % 32)
	bI = int32(int64(bH) + int64(int32(12)))
	if uint32(bI) < 8193 {
		goto L
	}
	dq = m.G0
	l = dq - 32
	m.G0 = l
	G = bI
s:
	dr = *(*int32)(unsafe.Add(a, _consts[48]))
	if dr != 0 {
		goto M
	}
	Fn3700(m)
	a = m.M
	goto s
H:
	if !(85 <= uint32(E)) {
		F = 2
		goto f
	}
	if !(87 <= uint32(E)) {
		F = 4
		goto f
	}
	if E == 90 {
		goto N
	}
	bC = 8
O:
	if E == 89 {
		goto P
	}
	bD = bC
Q:
	F = bD
	goto f
N:
	bC = 4
	goto O
P:
	bD = 2
	goto Q
q:
	dn = Fn3685(m, ar)
	a = m.M
	aA = dn
	goto J
I:
	if az*F+T <= U {
		aB = az
		goto p
	}
	h = aq
	goto a
r:
	do = Fn3685(m, h)
	a = m.M
	bE = do
	goto K
g:
	if uint32(ay) < 2147483647 {
		goto R
	}
	aJ = 2147483647
S:
	bN = b + r
	if k == 0 {
		goto T
	}
	bO = 1
	dW = 34
	*(*uint16)(unsafe.Add(a, uint32(bN+f<<(uint(bO)%32))+12)) = uint16(dW)
	bP = f + bO
	if bP < f {
		goto U
	}
	bQ = bP
V:
	ac = 0
	ad = bQ
t:
	if i <= ac {
		be = r
		cq = k
		ap = ad
		goto u
	}
	bT = b + 12
	bU = b + aJ
	g = r
	t = ac
	J = k
	c = ad
W:
	if cr != 67 {
		goto X
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bU+t<<1)+4)))
	e = dY
Y:
	if uint32(e) < 32 {
		goto h
	}
	if e == 34 {
		goto h
	}
	if e == 92 {
		goto h
	}
	if uint32(e+-57344) <= 4294965247 {
		goto v
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ft
	Fn1981(m, d+32, d, t, e)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto Z
	}
	fe = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.F64_eq(fe, float64(0)) != 0 {
		goto v
	}
h:
	ae = b + g
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	bV = i + 6 + c - t
	d1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bV <= d1 {
		aU = g
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bW = bV << 1
	bX = bW << (uint(aM) % 32)
	bY = int32(int64(bX) + int64(int32(12)))
	if uint32(bY) < 8193 {
		goto aa
	}
	d2 = m.G0
	u = d2 - 32
	m.G0 = u
	K = bY
w:
	d3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if d3 != 0 {
		goto ab
	}
	Fn3700(m)
	a = m.M
	goto w
b:
	bK = 2147483647
	if uint32(I) < uint32(bK) {
		goto ac
	}
	Z = bK
ad:
	aa = b + Z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	bL = f << (uint(k&31) % 32)
	if bL == 0 {
		r = Z
		goto g
	}
	bM = 12
	base.MemoryCopy(m, aa+bM, V+bM, bL)
	r = Z
	goto g
L:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bH)+int64(int32(19))))>>3))+uint32(_consts[49]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[5]))))
	aF = bJ * 12
	o = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	dE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	if uint32(dE) <= uint32(o) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))) = o + X
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[8]))
	dH = 254
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(o)>>4)))) = uint8(dH)
	if X == dF {
		I = o
		goto b
	}
	base.MemoryFill(m, b+o, int32(0), X)
	I = o
	goto b
af:
	I = aE
	goto b
ag:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dB
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	fm = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(fm) >> 20)
	dC = *(*int32)(unsafe.Add(a, _consts[52]))
	dD = Fn3670(m, dC, 33562026, l)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = l + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6]))) = n + W
	dw = *(*int32)(unsafe.Add(a, _consts[8]))
	dx = -2
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(n)>>4)))) = uint8(dx)
	if W == 0 {
		aE = n
		goto j
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dz+n, dy, W)
	aE = n
	goto j
M:
	ds = 0
	fi = *(*int64)(unsafe.Add(a, _consts[53]))
	fj = *(*int64)(unsafe.Add(a, _consts[54]))
	cs = fi + fj
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	fk = *(*int64)(unsafe.Add(a, _consts[56]))
	if fk < 51 {
		bi = bg
		goto ai
	}
	fl = *(*int64)(unsafe.Add(a, _consts[57]))
	ct = fl << 1
	cu = 134217728
	if ct < cu {
		goto aj
	}
	bh = cu
ak:
	if bg < bh {
		goto al
	}
	cv = bg
am:
	bi = cv
ai:
	cw = 134217728
	cx = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(cx) < uint64(cw) {
		goto an
	}
	as = 0
ao:
	cy = 1048576
	if uint64(cy) < uint64(as) {
		goto ap
	}
	cz = cy
aq:
	if uint64(as) < uint64(bi) {
		goto ar
	}
	cA = bi
as:
	if cs < cA {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn3719(m, cs)
	a = m.M
at:
	if uint32(G) < 8193 {
		goto au
	}
	dt = Fn3720(m, G, 0)
	a = m.M
	aE = dt
	goto j
aj:
	bh = ct
	goto ak
al:
	cv = bh
	goto am
an:
	as = int64(uint64(cw-cx) >> 2)
	goto ao
ap:
	cz = as
	goto aq
ar:
	cA = cz
	goto as
au:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[49]))))
	du = Fn3718(m, aC)
	a = m.M
	if du == 0 {
		goto ag
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[5]))))
	aD = aC * 12
	n = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[6])))
	dv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	if uint32(dv) <= uint32(n) {
		G = W
		goto s
	}
	goto ah
ae:
	dI = m.G0
	p = dI - 32
	m.G0 = p
	H = X
x:
	dJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if dJ != 0 {
		goto av
	}
	Fn3700(m)
	a = m.M
	goto x
aw:
	I = aI
	goto b
ax:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = dT
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	fr = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(fr) >> 20)
	dU = *(*int32)(unsafe.Add(a, _consts[52]))
	dV = Fn3670(m, dU, 33562026, p)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = p + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6]))) = q + Y
	dO = *(*int32)(unsafe.Add(a, _consts[8]))
	dP = -2
	*(*uint8)(unsafe.Add(a, uint32(dO+int32(uint32(q)>>4)))) = uint8(dP)
	if Y == 0 {
		aI = q
		goto k
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dR+q, dQ, Y)
	aI = q
	goto k
av:
	dK = 0
	fn = *(*int64)(unsafe.Add(a, _consts[53]))
	fo = *(*int64)(unsafe.Add(a, _consts[54]))
	cB = fn + fo
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	fp = *(*int64)(unsafe.Add(a, _consts[56]))
	if fp < 51 {
		bl = bj
		goto az
	}
	fq = *(*int64)(unsafe.Add(a, _consts[57]))
	cC = fq << 1
	cD = 134217728
	if cC < cD {
		goto aA
	}
	bk = cD
aB:
	if bj < bk {
		goto aC
	}
	cE = bj
aD:
	bl = cE
az:
	cF = 134217728
	cG = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(cG) < uint64(cF) {
		goto aE
	}
	at = 0
aF:
	cH = 1048576
	if uint64(cH) < uint64(at) {
		goto aG
	}
	cI = cH
aH:
	if uint64(at) < uint64(bl) {
		goto aI
	}
	cJ = bl
aJ:
	if cB < cJ {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn3719(m, cB)
	a = m.M
aK:
	if uint32(H) < 8193 {
		goto aL
	}
	dL = Fn3720(m, H, 0)
	a = m.M
	aI = dL
	goto k
aA:
	bk = cC
	goto aB
aC:
	cE = bk
	goto aD
aE:
	at = int64(uint64(cF-cG) >> 2)
	goto aF
aG:
	cI = at
	goto aH
aI:
	cJ = cI
	goto aJ
aL:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[49]))))
	dM = Fn3718(m, aG)
	a = m.M
	if dM == 0 {
		goto ax
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[5]))))
	aH = aG * 12
	q = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	dN = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	if uint32(dN) <= uint32(q) {
		H = Y
		goto x
	}
	goto ay
ac:
	Z = I
	goto ad
R:
	aJ = ay
	goto S
T:
	dX = 34
	*(*uint8)(unsafe.Add(a, uint32(bN+f)+12)) = uint8(dX)
	bR = f + 1
	if bR < f {
		goto aM
	}
	ab = bR
aN:
	if cr == 67 {
		ac = 0
		ad = ab
		goto t
	}
	if 1 <= i {
		goto aO
	}
	s = 0
c:
	ac = s
	ad = s + ab
	goto t
U:
	bQ = 2147483647
	goto V
aM:
	ab = 2147483647
	goto aN
aO:
	j = 0
aP:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+b+4+j))))
	aK = bS & 255
	if uint32(aK) < 32 {
		s = j
		goto c
	}
	if aK == 34 {
		s = j
		goto c
	}
	if aK == 92 {
		s = j
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(ab+r+b+12+j))) = uint8(bS)
	aL = j + 1
	if aL < i {
		j = aL
		goto aP
	}
	s = aL
	goto c
u:
	bf = b + be
	if cq == 0 {
		goto aQ
	}
	fa = 34
	*(*uint16)(unsafe.Add(a, uint32(bf+ap<<1)+12)) = uint16(fa)
aR:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap + 1
	m.G0 = d + 48
	return be
aS:
	be = bb
	cq = bc
	ap = bd
	goto u
X:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+t)+4)))
	e = dZ
	goto Y
y:
	cp = t + 1
	if cp != i {
		g = bb
		t = cp
		J = bc
		c = bd
		goto W
	}
	goto aS
v:
	if J != 0 {
		goto z
	}
	if uint32(e) < 256 {
		goto z
	}
	b4 = b + g
	*(*int32)(unsafe.Add(a, uint32(b4))) = c
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b6 = b5 << 1
	b7 = b6 + 12
	if uint32(b7) < 8193 {
		goto aT
	}
	ez = m.G0
	z = ez - 32
	m.G0 = z
	O = b7
A:
	eA = *(*int32)(unsafe.Add(a, _consts[48]))
	if eA != 0 {
		goto aU
	}
	Fn3700(m)
	a = m.M
	goto A
Z:
	return 0
i:
	b3 = Fn2048(m, aU, e)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b+b3)))
	bb = b3
	bc = J
	bd = ey
	goto y
d:
	b0 = 2147483647
	if uint32(N) < uint32(b0) {
		goto aV
	}
	ai = b0
aW:
	aj = b + ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	b1 = c << (uint(aM&31) % 32)
	if b1 == 0 {
		aU = ai
		goto i
	}
	b2 = 12
	base.MemoryCopy(m, aj+b2, ae+b2, b1)
	aU = ai
	goto i
aa:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bX)+int64(int32(19))))>>3))+uint32(_consts[49]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[5]))))
	aQ = bZ * 12
	w = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6])))
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	if uint32(eg) <= uint32(w) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6]))) = w + ag
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[8]))
	ej = 254
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(w)>>4)))) = uint8(ej)
	if ag == eh {
		N = w
		goto d
	}
	base.MemoryFill(m, b+w, int32(0), ag)
	N = w
	goto d
aY:
	N = aP
	goto d
aZ:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = ed
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	fy = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fy) >> 20)
	ee = *(*int32)(unsafe.Add(a, _consts[52]))
	ef = Fn3670(m, ee, 33562026, u)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6]))) = v + af
	d8 = *(*int32)(unsafe.Add(a, _consts[8]))
	d9 = -2
	*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(v)>>4)))) = uint8(d9)
	if af == 0 {
		aP = v
		goto l
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eb+v, ea, af)
	aP = v
	goto l
ab:
	d4 = 0
	fu = *(*int64)(unsafe.Add(a, _consts[53]))
	fv = *(*int64)(unsafe.Add(a, _consts[54]))
	cK = fu + fv
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	fw = *(*int64)(unsafe.Add(a, _consts[56]))
	if fw < 51 {
		bo = bm
		goto a1
	}
	fx = *(*int64)(unsafe.Add(a, _consts[57]))
	cL = fx << 1
	cM = 134217728
	if cL < cM {
		goto a2
	}
	bn = cM
a3:
	if bm < bn {
		goto a4
	}
	cN = bm
a5:
	bo = cN
a1:
	cO = 134217728
	cP = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(cP) < uint64(cO) {
		goto a6
	}
	au = 0
a7:
	cQ = 1048576
	if uint64(cQ) < uint64(au) {
		goto a8
	}
	cR = cQ
a9:
	if uint64(au) < uint64(bo) {
		goto ba
	}
	cS = bo
bb:
	if cK < cS {
		goto bc
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn3719(m, cK)
	a = m.M
bc:
	if uint32(K) < 8193 {
		goto bd
	}
	d5 = Fn3720(m, K, 0)
	a = m.M
	aP = d5
	goto l
a2:
	bn = cL
	goto a3
a4:
	cN = bn
	goto a5
a6:
	au = int64(uint64(cO-cP) >> 2)
	goto a7
a8:
	cR = au
	goto a9
ba:
	cS = cR
	goto bb
bd:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[49]))))
	d6 = Fn3718(m, aN)
	a = m.M
	if d6 == 0 {
		goto aZ
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[5]))))
	aO = aN * 12
	v = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[6])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	if uint32(d7) <= uint32(v) {
		K = af
		goto w
	}
	goto a0
aX:
	ek = m.G0
	x = ek - 32
	m.G0 = x
	L = ag
B:
	el = *(*int32)(unsafe.Add(a, _consts[48]))
	if el != 0 {
		goto be
	}
	Fn3700(m)
	a = m.M
	goto B
bf:
	N = aT
	goto d
bg:
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = ev
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	fD = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(fD) >> 20)
	ew = *(*int32)(unsafe.Add(a, _consts[52]))
	ex = Fn3670(m, ew, 33562026, x)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = x + 32
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6]))) = y + ah
	eq = *(*int32)(unsafe.Add(a, _consts[8]))
	er = -2
	*(*uint8)(unsafe.Add(a, uint32(eq+int32(uint32(y)>>4)))) = uint8(er)
	if ah == 0 {
		aT = y
		goto m
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, et+y, es, ah)
	aT = y
	goto m
be:
	em = 0
	fz = *(*int64)(unsafe.Add(a, _consts[53]))
	fA = *(*int64)(unsafe.Add(a, _consts[54]))
	cT = fz + fA
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	fB = *(*int64)(unsafe.Add(a, _consts[56]))
	if fB < 51 {
		br = bp
		goto bi
	}
	fC = *(*int64)(unsafe.Add(a, _consts[57]))
	cU = fC << 1
	cV = 134217728
	if cU < cV {
		goto bj
	}
	bq = cV
bk:
	if bp < bq {
		goto bl
	}
	cW = bp
bm:
	br = cW
bi:
	cX = 134217728
	cY = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(cY) < uint64(cX) {
		goto bn
	}
	av = 0
bo:
	cZ = 1048576
	if uint64(cZ) < uint64(av) {
		goto bp
	}
	c0 = cZ
bq:
	if uint64(av) < uint64(br) {
		goto br
	}
	c1 = br
bs:
	if cT < c1 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn3719(m, cT)
	a = m.M
bt:
	if uint32(L) < 8193 {
		goto bu
	}
	en = Fn3720(m, L, 0)
	a = m.M
	aT = en
	goto m
bj:
	bq = cU
	goto bk
bl:
	cW = bq
	goto bm
bn:
	av = int64(uint64(cX-cY) >> 2)
	goto bo
bp:
	c0 = av
	goto bq
br:
	c1 = c0
	goto bs
bu:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[49]))))
	eo = Fn3718(m, aR)
	a = m.M
	if eo == 0 {
		goto bg
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[5]))))
	aS = aR * 12
	y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[6])))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	if uint32(ep) <= uint32(y) {
		L = ah
		goto B
	}
	goto bh
aV:
	ai = N
	goto aW
C:
	cn = c + 1
	if cn < c {
		goto bv
	}
	co = cn
bw:
	bb = cl
	bc = cm
	bd = co
	goto y
bx:
	*(*uint8)(unsafe.Add(a, uint32(b+g+c)+12)) = uint8(e)
	cl = g
	cm = 0
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(b+ba+c<<1)+12)) = uint16(e)
	cl = ba
	cm = ck
	goto C
z:
	if J == 0 {
		goto bx
	}
	ba = g
	ck = J
	goto D
e:
	b9 = 1
	ca = 2147483647
	if uint32(Q) < uint32(ca) {
		goto by
	}
	R = ca
bz:
	a2 = b + R
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(a2))) = c
	if c < cb {
		a9 = b9
		goto E
	}
	cc = c & 3
	if uint32(c) < 4 {
		a6 = 0
		goto bA
	}
	a3 = R
	a4 = g
	cd = 0
bB:
	an = b + a3
	ce = 12
	ao = b + a4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ce))))
	*(*uint16)(unsafe.Add(a, uint32(an+ce))) = uint16(e5)
	cf = 14
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+13))))
	*(*uint16)(unsafe.Add(a, uint32(an+cf))) = uint16(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cf))))
	*(*uint16)(unsafe.Add(a, uint32(an+16))) = uint16(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+15))))
	*(*uint16)(unsafe.Add(a, uint32(an+18))) = uint16(e8)
	cg = 4
	a5 = cd + cg
	if c&2147483644 != a5 {
		a3 = a3 + 8
		a4 = a4 + cg
		cd = a5
		goto bB
	}
	if cc == 0 {
		a9 = b9
		goto E
	}
	a6 = a5
bA:
	a7 = bT + (g + a6)
	a8 = bT + (R + a6<<1)
	ch = cc
bC:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(e9)
	ci = 1
	cj = ch + -1
	if cj != 0 {
		a7 = a7 + ci
		a8 = a8 + 2
		ch = cj
		goto bC
	}
	a9 = ci
E:
	ba = R
	ck = a9
	goto D
aT:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b6+19)>>3))+uint32(_consts[49]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[5]))))
	aY = b8 * 12
	B = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6])))
	eN = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	if uint32(eN) <= uint32(B) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6]))) = B + al
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[8]))
	eQ = 254
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(B)>>4)))) = uint8(eQ)
	if al == eO {
		Q = B
		goto e
	}
	base.MemoryFill(m, b+B, int32(0), al)
	Q = B
	goto e
bE:
	Q = aX
	goto e
bF:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eK
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	fI = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fI) >> 20)
	eL = *(*int32)(unsafe.Add(a, _consts[52]))
	eM = Fn3670(m, eL, 33562026, z)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = z + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6]))) = A + ak
	eF = *(*int32)(unsafe.Add(a, _consts[8]))
	eG = -2
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(A)>>4)))) = uint8(eG)
	if ak == 0 {
		aX = A
		goto n
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eI+A, eH, ak)
	aX = A
	goto n
aU:
	eB = 0
	fE = *(*int64)(unsafe.Add(a, _consts[53]))
	fF = *(*int64)(unsafe.Add(a, _consts[54]))
	c2 = fE + fF
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	fG = *(*int64)(unsafe.Add(a, _consts[56]))
	if fG < 51 {
		bu = bs
		goto bH
	}
	fH = *(*int64)(unsafe.Add(a, _consts[57]))
	c3 = fH << 1
	c4 = 134217728
	if c3 < c4 {
		goto bI
	}
	bt = c4
bJ:
	if bs < bt {
		goto bK
	}
	c5 = bs
bL:
	bu = c5
bH:
	c6 = 134217728
	c7 = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(c7) < uint64(c6) {
		goto bM
	}
	aw = 0
bN:
	c8 = 1048576
	if uint64(c8) < uint64(aw) {
		goto bO
	}
	c9 = c8
bP:
	if uint64(aw) < uint64(bu) {
		goto bQ
	}
	da = bu
bR:
	if c2 < da {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn3719(m, c2)
	a = m.M
bS:
	if uint32(O) < 8193 {
		goto bT
	}
	eC = Fn3720(m, O, 0)
	a = m.M
	aX = eC
	goto n
bI:
	bt = c3
	goto bJ
bK:
	c5 = bt
	goto bL
bM:
	aw = int64(uint64(c6-c7) >> 2)
	goto bN
bO:
	c9 = aw
	goto bP
bQ:
	da = c9
	goto bR
bT:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[49]))))
	eD = Fn3718(m, aV)
	a = m.M
	if eD == 0 {
		goto bF
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[5]))))
	aW = aV * 12
	A = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[6])))
	eE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	if uint32(eE) <= uint32(A) {
		O = ak
		goto A
	}
	goto bG
bD:
	eR = m.G0
	C = eR - 32
	m.G0 = C
	P = al
F:
	eS = *(*int32)(unsafe.Add(a, _consts[48]))
	if eS != 0 {
		goto bU
	}
	Fn3700(m)
	a = m.M
	goto F
bV:
	Q = a1
	goto e
bW:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = e2
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	fN = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(fN) >> 20)
	e3 = *(*int32)(unsafe.Add(a, _consts[52]))
	e4 = Fn3670(m, e3, 33562026, C)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = C + 32
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6]))) = D + am
	eX = *(*int32)(unsafe.Add(a, _consts[8]))
	eY = -2
	*(*uint8)(unsafe.Add(a, uint32(eX+int32(uint32(D)>>4)))) = uint8(eY)
	if am == 0 {
		a1 = D
		goto o
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, e0+D, eZ, am)
	a1 = D
	goto o
bU:
	eT = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[53]))
	fK = *(*int64)(unsafe.Add(a, _consts[54]))
	db = fJ + fK
	bv = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	fL = *(*int64)(unsafe.Add(a, _consts[56]))
	if fL < 51 {
		bx = bv
		goto bY
	}
	fM = *(*int64)(unsafe.Add(a, _consts[57]))
	dc = fM << 1
	dd = 134217728
	if dc < dd {
		goto bZ
	}
	bw = dd
b0:
	if bv < bw {
		goto b1
	}
	de = bv
b2:
	bx = de
bY:
	df = 134217728
	dg = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(dg) < uint64(df) {
		goto b3
	}
	ax = 0
b4:
	dh = 1048576
	if uint64(dh) < uint64(ax) {
		goto b5
	}
	di = dh
b6:
	if uint64(ax) < uint64(bx) {
		goto b7
	}
	dj = bx
b8:
	if db < dj {
		goto b9
	}
	*(*int64)(unsafe.Add(a, _consts[53])) = 0
	Fn3719(m, db)
	a = m.M
b9:
	if uint32(P) < 8193 {
		goto ca
	}
	eU = Fn3720(m, P, 0)
	a = m.M
	a1 = eU
	goto o
bZ:
	bw = dc
	goto b0
b1:
	de = bw
	goto b2
b3:
	ax = int64(uint64(df-dg) >> 2)
	goto b4
b5:
	di = ax
	goto b6
b7:
	dj = di
	goto b8
ca:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[49]))))
	eV = Fn3718(m, aZ)
	a = m.M
	if eV == 0 {
		goto bW
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[5]))))
	a0 = aZ * 12
	D = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	eW = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	if uint32(eW) <= uint32(D) {
		P = am
		goto F
	}
	goto bX
by:
	R = Q
	goto bz
bv:
	co = 2147483647
	goto bw
aQ:
	fb = 34
	*(*uint8)(unsafe.Add(a, uint32(bf+ap)+12)) = uint8(fb)
	goto aR
}
func Fn1714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, e, B, C, D, E, F, l, n, G, H, I, J, o, K int32
	var L, N, p, q, O, h, P, Q int32
	var i, R, r, s, d, t, S, T, u, U, f, v, c, V float64
	var W, X, Y, Z, aa, ab, ac, j, w, ad, ae, af, ag, ah, ai, aj int64
	var k, ak, g, x, al, am, an, ao, y, ap, aq, ar, as, at, au, av int64
	var aw, z, ax, ay, az, aA, aB, aC, aD, aE int64
	A = m.G0
	b = A - 288
	m.G0 = b
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(W)
	switch e {
	case 0:
		goto j
	default:
	case 7:
		goto k
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Fn1708(m, b+272, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_eq(R, float64(0)) != 0 {
		goto l
	}
	d = float64(47936)
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn1760(m, b+272, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = *(*int64)(unsafe.Add(a, uint32(b)+280))
	l = base.I32_wrap_i64(j)
	if l|128 == 195 {
		goto m
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	n = base.I32_wrap_i64(w)
	if n == 7 {
		goto e
	}
	if n != 33 {
		goto n
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	Fn1770(m, b+256, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	S = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = ag
	u = S
o:
	if base.I32_wrap_i64(k) != 0 {
		g = k
		f = u
		goto p
	}
q:
	Fn1881(m, b+272, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	U = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = ak
	f = U
p:
	Fn1881(m, b+224, 7)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if g != 1 {
		goto r
	}
	h = base.B2i32(x == 1) & base.F64_eq(f, v)
f:
	if base.B2i32(l|base.I32_trunc_sat_f64_u(t) == 0)&h != 1 {
		c = d
		goto a
	}
	switch e + -4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 24:
		goto z
	case 25:
		goto A
	case 26:
		goto B
	case 27:
		goto C
	case 28:
		goto D
	case 45:
		goto E
	case 46:
		goto F
	}
a:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4676873863814971392
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = c
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn1710(m, b+208, b+64, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+208))
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4672651739164311552
	if z&4294967167 == 67 {
		goto G
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn1507(m, b+272, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
G:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn1710(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 288
	return
k:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676815589698699264
	goto h
j:
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676812291163815936
	goto h
c:
	return
l:
	if e != 6 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))))
	if E&7 == 1 {
		goto I
	}
	r = float64(47976)
J:
	d = r
	goto b
H:
	if 9 <= uint32(e+-40) {
		goto K
	}
	d = float64(47992)
	goto b
I:
	r = float64(47952)
	goto J
K:
	if e&-33 == 2 {
		d = float64(48008)
		goto b
	}
	s = float64(47920)
	switch e + -1 {
	case 0, 34:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = s
		goto b
	case 8:
		goto M
	case 9:
		goto N
	case 35:
		goto i
	default:
	}
	if e == 67 {
		goto i
	}
	if e != 195 {
		d = s
		goto b
	}
i:
	d = float64(48040)
	goto b
L:
	d = float64(48024)
	goto b
M:
	d = float64(48064)
	goto b
N:
	d = float64(48056)
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4676873863814971392
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	if j&4294967167 == 67 {
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn1507(m, b+272, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	goto g
e:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = J + base.I32_trunc_sat_f64_u(T)
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	k = aj
	u = base.F64_convert_i32_s(K)
	goto o
n:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn1768(m, b+272, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I != 7 {
		goto q
	}
	goto e
r:
	p = base.I32_wrap_i64(x)
	q = base.I32_wrap_i64(g)
	if q&-129 != 67 {
		goto O
	}
	if p&-129 == 67 {
		al = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
		am = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
		O = Fn3789(m, b+96, b+80)
		a = m.M
		h = base.B2i32(O != 0)
		goto f
	}
O:
	if q != p {
		c = d
		goto a
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(f) == base.I32_trunc_sat_f64_u(v))
	goto f
F:
	c = float64(48296)
	goto a
E:
	c = float64(48272)
	goto a
A:
	c = float64(48248)
	goto a
y:
	c = float64(48232)
	goto a
x:
	c = float64(48208)
	goto a
w:
	c = float64(48192)
	goto a
s:
	c = float64(48176)
	goto a
t:
	c = float64(48160)
	goto a
D:
	c = float64(48144)
	goto a
z:
	c = float64(48128)
	goto a
B:
	c = float64(48112)
	goto a
C:
	c = float64(48096)
	goto a
u:
	c = float64(48088)
	goto a
v:
	c = float64(48080)
	goto a
}
func Fn1744(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, b, k, r, ai, B, aj, ak, C, al, s, D, h, E, t int32
	var c, am, F, f, u, an, ao, d, v, w, ap, aq, x, y, ar, as int32
	var G, at, H, I, e, i, J, K, z, l, au, av, aw, n, o, ax int32
	var ay, az, A, L, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var N, aJ, aK, O, P, aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, aT int64
	var S, p, aU, aV, aW, T, q, aX, aY, aZ, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad int64
	var a0, a1, a2, g, a3, a4, j, a5, ae, af float64
	_, _, _, _, _ = ag, ai, ak, am, ay
	ag = 0
	ah = m.G0
	b = ah - 464
	m.G0 = b
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	k = *(*int32)(unsafe.Add(a, _consts[60]))
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	if r <= k {
		goto d
	}
	a0 = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(a0, float64(0)) != 0 {
		goto f
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, _consts[63]))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(a1)+k<<1)+4)))
	s = B
	D = aj
g:
	if D != 60 {
		goto d
	}
	h = k + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 0
	if r <= h {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	t = r
	c = h
	g = float64(0)
i:
	am = 0
	a3 = *(*float64)(unsafe.Add(a, _consts[63]))
	F = base.I32_trunc_sat_f64_u(a3)
	f = s + F
	a4 = *(*float64)(unsafe.Add(a, _consts[62]))
	u = base.F64_eq(a4, float64(0))
	if u != 0 {
		goto j
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1)+4)))
	d = an
k:
	if d == 62 {
		goto l
	}
	if d&64512 != 55296 {
		goto m
	}
	v = 1
	w = c + v
	if t <= w {
		e = d
		j = g
		i = v
		goto b
	}
	if u != 0 {
		goto n
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1)+4)))
	x = ap
o:
	if x&64512 != 56320 {
		e = d
		j = g
		i = v
		goto b
	}
	e = d<<10 + x + -56613888
	j = g
	i = 2
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	Fn1987(m, b+448, e, b+192)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	J = 72
	K = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[5]))))
	z = E * 12
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(au) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = l + K
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(l)>>4)))) = uint8(J)
	n = l
r:
	o = s + n
	if e != 0 {
		goto s
	}
	O = -2243003720663040
t:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(n)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn1696(m, b+368, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn1710(m, b+448, b+160, b+144)
	a = m.M
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[60]))
	A = az + i
	*(*int32)(unsafe.Add(a, _consts[60])) = A
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	if A < L {
		t = L
		c = A
		g = j
		goto i
	}
h:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = 4676386780163866624
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn1719(m, b, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = 4676397775280144384
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1719(m, b, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = 4676392277722005504
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn1719(m, b, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	Z = 4676392277722005504
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn1719(m, b, b+208)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = 4676392277722005504
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	Fn1719(m, b, b+224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = 4676382382117355520
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn1719(m, b, b+240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, _consts[63]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(a2)+k)+4)))
	s = C
	D = al
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 1
	if h == c {
		goto u
	}
	if base.F64_eq(g, float64(0)) != 0 {
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
c:
	m.G0 = b + 464
	return
j:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+c)+4)))
	d = ao
	goto k
m:
	if d == 92 {
		goto x
	}
	e = d
	j = g
	i = 1
	goto b
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+w)+4)))
	x = aq
	goto o
x:
	y = c + 1
	if t <= y {
		goto e
	}
	if u != 0 {
		goto y
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f+y<<1)+4)))
	G = ar
z:
	if G != 117 {
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = c + 2
	H = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = H | 16
	I = Fn2060(m, 117)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[64])) = H
	if I <= -1 {
		goto v
	}
	e = I
	j = float64(1)
	i = at
	goto b
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+y)+4)))
	G = as
	goto z
q:
	aw = Fn3698(m, K, J)
	a = m.M
	n = aw
	goto r
s:
	O = base.I64_reinterpret_f64(base.F64_convert_i32_u(e))
	goto t
a:
	return
w:
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 0
	ae = base.F64_convert_i32_s(c)
	af = base.F64_convert_i32_s(h)
	if aB != 195 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn2109(m, l0, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
A:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	T = 67
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	Fn2166(m, l0, b+96, b+80, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1746(m *base.Module) int32 {
	a := m.M
	var av, aw, b, i, w, I, ax, J, ay, az, K, aA, h, r, aB, L int32
	var N, x, y, O, aC, aD, z, P, k, l, n, Q, aE, aF, aG, d int32
	var aH, aI, R, j, aJ, f, e, A, S, T, aK, U, V, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, W, s, o, aU, B, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, X, Y, Z, a3, t, aa, a4, u, a5, a6, C, p, v int32
	var a7, a8, D, ab, a9, ac, ba, ad, bb, bc, bd, be, bf, bg, g, bh int32
	var bi, E, bj, bk, bl, bm, bn, bo, F, q, bp, bq, br, c, bs int32
	var G, ae, af, H, bt, bu, bv, bw, bx, by, bz, ag, bA, bB, bC, bD float64
	var bE, bF, bG float64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = av, ax, az, aB, aJ, aO, aR, aX, a0, a4, ba, bb, be, bj, bm, bp
	av = 0
	aw = m.G0
	b = aw - 240
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	if i < w {
		goto k
	}
	I = 1
	*(*int32)(unsafe.Add(a, _consts[66])) = I
	k = -1
	l = I
c:
	*(*int32)(unsafe.Add(a, _consts[60])) = l + i
	c = k
a:
	m.G0 = b + 240
	return c
l:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = 4676419765512699904
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1719(m, A, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = i + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = n
	if w <= n {
		goto n
	}
	Q = r + base.I32_trunc_sat_f64_u(H)
	if base.F64_eq(G, float64(0)) != 0 {
		goto o
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Q+n<<1)+4)))
	d = aE
p:
	aH = Fn1990(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH <= -1 {
		goto q
	}
	c = -2
	goto a
k:
	G = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(G, float64(0)) != 0 {
		goto r
	}
	ax = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*float64)(unsafe.Add(a, _consts[63]))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(ae)+i<<1)+4)))
	h = ay
	r = J
	H = ae
s:
	aB = 0
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	N = 1
	*(*int32)(unsafe.Add(a, _consts[66])) = N
	if h&64512 != 55296 {
		goto e
	}
	if L&144 == 0 {
		goto e
	}
	x = 1
	y = i + x
	if w <= y {
		k = h
		l = x
		goto c
	}
	O = r + base.I32_trunc_sat_f64_u(H)
	if base.F64_eq(G, float64(0)) != 0 {
		goto t
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(O+y<<1)+4)))
	z = aC
u:
	if z&64512 != 56320 {
		k = h
		l = x
		goto c
	}
	P = 2
	*(*int32)(unsafe.Add(a, _consts[66])) = P
	k = h<<10 + z + -56613888
	l = P
	goto c
r:
	az = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, _consts[63]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(af)+i)+4)))
	h = aA
	r = K
	H = af
	goto s
e:
	if h == 92 {
		goto m
	}
	k = h
	l = N
	goto c
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O+y)+4)))
	z = aD
	goto u
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+n)+4)))
	d = aG
	goto p
n:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = 4673161912559599616
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	Fn1719(m, n, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
q:
	R = 1
	j = int32(uint32(L)>>4) & R
	aJ = 0
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	e = f + R
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	A = 8
	switch d + -98 {
	case 0:
		c = A
		goto a
	case 1:
		goto v
	default:
	case 4:
		goto w
	case 12:
		goto x
	case 16:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 22:
		goto C
	}
	if d&65528 != 48 {
		goto D
	}
	if j == 0 {
		goto E
	}
	if d != 48 {
		Z = A
		goto F
	}
	B = 0
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	if aV <= e {
		c = B
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	if aW <= e {
		X = -1
		goto f
	}
	bw = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(bw, float64(0)) != 0 {
		goto G
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, _consts[63]))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY+base.I32_trunc_sat_f64_u(bx)+e<<1)+4)))
	Y = aZ
H:
	if uint32(Y+-58) < 4294967286 {
		c = B
		goto a
	}
	Z = B
F:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = 4676470343047577600
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn1719(m, Z, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aM = *(*int32)(unsafe.Add(a, _consts[61]))
	if aM <= e {
		o = -1
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[61]))
	if aN <= e {
		W = -1
		goto h
	}
	bt = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(bt, float64(0)) != 0 {
		goto I
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, _consts[63]))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(bu)+e<<1)+4)))
	s = aQ
J:
	if uint32(s&-33+-91) < 4294967270 {
		o = s
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = f + 2
	c = s & 31
	goto a
A:
	U = Fn2060(m, 117)
	a = m.M
	if -1 < U {
		c = U
		goto a
	}
	V = 117
	if j == 0 {
		c = V
		goto a
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = al
	am = 4676408770396422144
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Fn1719(m, V, b+64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	S = Fn2060(m, 120)
	a = m.M
	if -1 < S {
		c = S
		goto a
	}
	T = 120
	if j == 0 {
		c = T
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = 4676403272838283264
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	Fn1719(m, T, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c = 12
	goto a
B:
	c = 11
	goto a
z:
	c = 9
	goto a
y:
	c = 13
	goto a
x:
	c = 10
	goto a
g:
	if j != 0 {
		goto K
	}
	if o == 95 {
		goto L
	}
	if uint32(o+-58) < 4294967286 {
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, _consts[60])) = f + 2
	c = o & 31
	goto a
h:
	s = W
	goto J
I:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = *(*float64)(unsafe.Add(a, _consts[63]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(bv)+e)+4)))
	W = aT
	goto h
M:
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	c = 92
	goto a
K:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = 4676414267954561024
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn1719(m, o, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if d&65534 != 56 {
		goto N
	}
	if j == 0 {
		c = d
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = 4676470343047577600
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn1719(m, d, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	t = d + -48
	aa = *(*int32)(unsafe.Add(a, _consts[61]))
	if aa <= e {
		c = t
		goto a
	}
	a4 = 0
	bz = *(*float64)(unsafe.Add(a, _consts[63]))
	u = r + base.I32_trunc_sat_f64_u(bz)
	ag = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(ag, float64(0)) != 0 {
		goto O
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(u+e<<1)+4)))
	C = a5
P:
	if uint32(C+-56) < 4294967288 {
		c = t
		goto a
	}
	p = C + t<<3 + -48
	if 255 < uint32(p) {
		c = t
		goto a
	}
	v = f + 2
	*(*int32)(unsafe.Add(a, _consts[60])) = v
	if v < aa {
		goto Q
	}
	c = p
	goto a
f:
	Y = X
	goto H
G:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, _consts[63]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(by)+e)+4)))
	X = a2
	goto f
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+e)+4)))
	C = a6
	goto P
Q:
	if base.F64_ne(ag, float64(0)) != 0 {
		goto R
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+v)+4)))
	D = a7
S:
	if 4294967288 <= uint32(D+-56) {
		goto T
	}
	c = p
	goto a
R:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(u+v<<1)+4)))
	D = a8
	goto S
T:
	ab = D + p<<3 + -48
	if 255 < uint32(ab) {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = f + 3
	c = ab
	goto a
N:
	if j == 0 {
		goto i
	}
	ac = b + 128
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u((base.B2i32(uint32(d+-123) < 3) | (base.B2i32(d == 93) | (base.B2i32(d == 91) | (base.B2i32(d&-2 == 40) | (base.B2i32(d == 63) | (base.B2i32(d == 43) | (base.B2i32(d&-5 == 42) | (base.B2i32(d == 36) | base.B2i32(d&-3 == 92))))))))) & 1)
	if d&65533 == 45 {
		goto i
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(bA, float64(0)) != 0 {
		goto l
	}
i:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = f
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	if ad <= f {
		g = -1
		goto j
	}
	bB = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(bB, float64(0)) != 0 {
		goto U
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*float64)(unsafe.Add(a, _consts[63]))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc+base.I32_trunc_sat_f64_u(bC)+f<<1)+4)))
	g = bd
j:
	*(*int32)(unsafe.Add(a, _consts[66])) = 1
	if g&-1024 != 55296 {
		q = g
		goto d
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[64]))
	if bi&144 == bh {
		q = g
		goto d
	}
	E = f + 1
	if ad <= E {
		q = g
		goto d
	}
	bE = *(*float64)(unsafe.Add(a, _consts[62]))
	if base.F64_eq(bE, float64(0)) != 0 {
		goto V
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, _consts[63]))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(bF)+E<<1)+4)))
	F = bl
W:
	if F&64512 != 56320 {
		q = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 2
	q = g<<10 + F + -56613888
d:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[66]))
	br = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bq + br
	c = q
	goto a
U:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = *(*float64)(unsafe.Add(a, _consts[63]))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(bD)+f)+4)))
	g = bg
	goto j
V:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, _consts[63]))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(bG)+E)+4)))
	F = bo
	goto W
}
func Fn1818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, W, k, z, d, A, X, Y, B, C, Z, aa, o, D, E int64
	var ab, ac, ad, F, ae, af, ag, ah, ai, aj, ak, al, am, p, an, ao int64
	var G, ap, aq, ar, H, as, at, au, av, l, aw, ax int64
	var ay, b, h, e, az, aA, aB, I, aC, aD, aE, J, aF, q, K, aG int32
	var aH, aI, aJ, aK, aL, aM, r, s, L, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV int32
	var aW, aX, t, N, u, aY, O, P, aZ, f, v, Q, w, R, S, x float64
	var a0, T, U, a1, g, y, V, n, i float64
	j = 0
	ay = m.G0
	b = ay - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = h + base.I32_trunc_sat_f64_u(aW)
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(az) < 2 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aA) < 2 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(h+aB)+8))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
m:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != 0 {
		goto n
	}
o:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	B = 4677294976768409600
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn1888(m, b+304, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+304))
	o = *(*int64)(unsafe.Add(a, uint32(b)+312))
	D = o & 4294967295
	if D != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(N) != 0 {
		goto h
	}
	u = float64(0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q&-129 == 67 {
		i = u
		goto d
	}
	if q < 6 {
		i = u
		goto d
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aY) == 0) != 0 {
		i = u
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	K = base.I32_wrap_i64(E)
	if K == 7 {
		goto i
	}
	if K != 33 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn1818(m, b+304, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(F+-1) {
		goto q
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+304))
	P = float64(0)
	f = base.F64_convert_i32_u(base.F64_gt(O, P) | base.F64_lt(O, P) ^ 1)
e:
	v = float64(0)
	if base.F64_gt(f, v)|base.F64_lt(f, v) != 0 {
		goto r
	}
	Q = float64(1)
s:
	i = Q
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 320
	return
b:
	Fn3696(m, 42, 26296)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+aE)))
	if d != 0 {
		goto t
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	goto c
l:
	if c&4398046511104 == 0 {
		goto u
	}
	I = b + 304
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = W
	t = aX
v:
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = t
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		goto o
	}
	goto m
u:
	k = int64(uint64(c)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto v
t:
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		J = b + 304
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
h:
	if D != 6 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn2465(m, b+304, b+176, b+160, b+144)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+304))
	p = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = w
	if 1 < uint64(p+-1) {
		goto y
	}
	R = float64(0)
	r = base.F64_gt(w, R) | base.F64_lt(w, R)
j:
	S = base.F64_convert_i32_s(r)
	x = float64(0)
	s = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if s&-129 == 67 {
		n = x
		goto g
	}
	if s < 6 {
		n = x
		goto g
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0) != 0 {
		n = x
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	ap = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	L = base.I32_wrap_i64(G)
	if L == 7 {
		goto k
	}
	if L != 33 {
		goto z
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	Fn1818(m, b+304, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(H+-1) {
		goto A
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	g = base.F64_convert_i32_u(base.F64_gt(T, U) | base.F64_lt(T, U) ^ 1)
f:
	y = float64(0)
	if base.F64_gt(g, y)|base.F64_lt(g, y) != 0 {
		goto B
	}
	V = float64(1)
C:
	n = V
g:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = n
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	aw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	aS = Fn3803(m, b+64, b+48)
	a = m.M
	switch aS {
	case 0, 2:
		goto D
	default:
		i = S
		goto d
	}
i:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(aZ))+4)))
	f = base.F64_convert_i32_u(aK & 1)
	goto e
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn1768(m, b+288, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aJ != 7 {
		f = float64(0)
		goto e
	}
	goto i
q:
	if base.B2i32(F == 0) != 0 {
		f = base.F64_convert_i32_u(int32(1))
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	aH = Fn3682(m, b+16)
	a = m.M
	f = base.F64_convert_i32_u(base.B2i32(aH == 0))
	goto e
r:
	Q = v
	goto s
D:
	Fn3696(m, 42, 64528)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3696(m, 42, 64456)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if base.B2i32(p == 0) != 0 {
		r = 0
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	aM = Fn3682(m, b+128)
	a = m.M
	r = aM
	goto j
k:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(a1))+4)))
	g = base.F64_convert_i32_u(aR & 1)
	goto f
z:
	au = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn1768(m, b+288, b+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aQ != 7 {
		g = float64(0)
		goto f
	}
	goto k
A:
	if base.B2i32(H == 0) != 0 {
		g = base.F64_convert_i32_u(int32(1))
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	aO = Fn3682(m, b+96)
	a = m.M
	g = base.F64_convert_i32_u(base.B2i32(aO == 0))
	goto f
B:
	V = y
	goto C
}
func Fn1852(m *base.Module) int32 {
	b := m.M
	var S, a, g, T, h, i, j, e, d, U, V, W, c, f, k, l int32
	var n, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o int32
	var p, q, r, s, t, ak, u, v, w, x, al, am, y, z, A, B int64
	var an, ao, C, D, E, F, ap, aq, G, H, I, J, ar, as, K, L int64
	var N, at, au, av, aw, ax, O, P, ay, az, aA, aB, Q, R, aC, aD int64
	var aE, aF int64
	S = m.G0
	a = S - 704
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[67]))
	if g != 0 {
		o = g
		goto b
	}
	T = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	U = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if uint32(U) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6]))) = d + j
	V = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(V+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = T + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474977759232
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(b, _consts[67])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(c)
	p = 4677274086047481856
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = p
	q = 4680248265000615936
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	ak = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = q
	Fn1812(m, a+688, a+384, a+368, a+352, 10)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 4659079367631044608
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	w = 4680247715244802048
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = x
	al = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	Fn1812(m, a+688, a+336, a+320, a+304, 10)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 4659096959817089024
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = z
	A = 4680248814756429824
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = B
	an = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ao
	Fn1812(m, a+688, a+288, a+272, a+256, 10)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = D
	E = 4680247165488988160
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	ap = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	Fn1812(m, a+688, a+240, a+224, a+208, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = H
	I = 4680249364512243712
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	ar = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	Fn1812(m, a+688, a+192, a+176, a+160, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4635329916471083008
	ac = *(*int32)(unsafe.Add(b, _consts[69]))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[69])) = 1
	K = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	Fn1768(m, a+688, a+144)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = 4645322278144311296
	ae = Fn1852(m)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(ae)
	N = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	at = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ax
	Fn1532(m, a+624, a+128, a+112, a+96, 0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = O
	P = 4679811758884388864
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = P
	ay = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = O
	Fn1812(m, a+688, a+80, a+64, a+48, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = 4676843077489393664
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = R
	*(*int64)(unsafe.Add(b, uint32(a))) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	aC = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aD
	aE = *(*int64)(unsafe.Add(b, _consts[58]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	Fn1812(m, a+688, a+32, a+16, a, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[67]))
	o = aj
b:
	m.G0 = a + 704
	return o
c:
	W = Fn3698(m, j, i)
	b = m.M
	c = W
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, ax, ay, G, H, az, aA, aB, aC, aD, aE, I, d, J, aF int64
	var aG, K, e, L, aH, aI, N, aJ, aK, O, P, aL, aM, aN, aO, aP int64
	var aQ, Q, aR, aS, R, S, aT, aU, aV, aW, aX, aY int64
	var aZ, b, s, T, g, a0, U, V, t, i, a1, a2, a3, a4, j, a5 int32
	var W, k, X, a6, a7, u, Y, a8, a9, ba, Z, bb, bc, bd, be, aa int32
	var ab, ac, ad, v, w, l, ae, n, o, af, bf, ag, ah, x, p, bg int32
	var bh, bi, bj, f, ai, aj, q, ak, al, h, r, y, z, A, am, an int32
	var bk, bl, B, bm, bn, C, ao, bo, bp, bq, D, ap, br, bs int32
	var bt, aq, ar, bu, bv, c, as, at, au, bw, bx, av, aw, by, bz float64
	E = 0
	aZ = m.G0
	b = aZ - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = base.I32_trunc_sat_f64_u(bt)
	g = s + T
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch a0 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Q+-1) {
		goto p
	}
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto e
	}
a:
	m.G0 = b + 288
	return
q:
	Fn3696(m, 45, 6032)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a9 != 0 {
		goto r
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bb != 1 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bd != 0 {
		goto t
	}
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
d:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	as = float64(0)
	if base.F64_gt(c, as) == 0 {
		goto f
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto f
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		ab = 0
		goto u
	}
f:
	ab = base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0))
u:
	if base.F64_lt(c, as)|base.F64_gt(c, float64(4.294967295e+09))|ab == 1 {
		goto q
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_s(c)
v:
	w = 0
	if w < v {
		goto w
	}
	l = w
x:
	ae = 4
	if ae < l {
		goto y
	}
	n = ae
z:
	if 16777217 <= l {
		goto A
	}
	o = n << 3
	af = o + 16
	if uint32(af) < 8193 {
		goto B
	}
	bf = Fn3698(m, af, 72)
	a = m.M
	f = bf
h:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aj + f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	ak = f + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	if o == ai {
		goto C
	}
	base.MemoryFill(m, aj+ak, int32(0), o)
C:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto i
	}
	h = base.I32_trunc_sat_f64_u(c)
D:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	y = r + f
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) <= uint32(h) {
		B = r
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(A) <= uint32(h) {
		B = r
		goto j
	}
	if uint32(z) < uint32(A) {
		goto E
	}
	am = A
F:
	an = (am - h) << 3
	if an == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryFill(m, r+bk+h<<3, int32(0), an)
G:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	B = bl
j:
	*(*int32)(unsafe.Add(a, uint32(B+f))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(N+-1) {
		goto H
	}
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto k
	}
	goto a
m:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	t = U * 12
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if uint32(a1) <= uint32(i) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6]))) = i + V
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = 72
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>4)))) = uint8(a3)
	j = i
J:
	a5 = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	k = W + j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	X = j + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, W+X, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(F+-1) {
		goto K
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto l
	}
	goto a
I:
	a4 = Fn3698(m, V, 72)
	a = m.M
	j = a4
	goto J
l:
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bu) == 73696 {
		goto a
	}
	G = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	Fn1778(m, b+272, b+128, b+112, 132808088)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if u&-129 == 67 {
		goto a
	}
	if u < 6 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Y = 0
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bv) != Y) == Y {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn1787(m, b+240, b+96, b+80)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto a
K:
	if F == 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	a6 = Fn3682(m, b+144)
	a = m.M
	if a6 == 0 {
		goto a
	}
	goto l
b:
	return
r:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(s+ba)))
	if d == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		Z = b + 272
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
t:
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(s+be)))
	if e == 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		aa = b + 272
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	ac = 2147483647
M:
	if base.F64_ne(c, c) != 0 {
		goto N
	}
	ad = ac
O:
	v = ad
	goto v
L:
	ac = -2147483648
	goto M
N:
	ad = 0
	goto O
w:
	l = v
	goto x
y:
	n = l
	goto z
A:
	Fn3766(m, base.I64_extend_i32_u(n))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[49]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[5]))))
	x = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if !(uint32(bg) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = p + ah
		bh = *(*int32)(unsafe.Add(a, _consts[8]))
		bi = 72
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(p)>>4)))) = uint8(bi)
		f = p
		goto h
	}
	bj = Fn3698(m, ah, 72)
	a = m.M
	f = bj
	goto h
i:
	if base.F64_gt(c, float64(0)) != 0 {
		goto P
	}
	al = 0
Q:
	h = al
	goto D
P:
	al = -1
	goto Q
E:
	am = z
	goto F
k:
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bw) == 73696 {
		goto a
	}
	O = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn1778(m, b+272, b+208, b+192, 132808088)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if C&-129 == 67 {
		goto a
	}
	if C < 6 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ao = 0
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bx) != ao) == ao {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn1787(m, b+240, b+176, b+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto a
H:
	if N == 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	bm = Fn3682(m, b+224)
	a = m.M
	if bm == 0 {
		goto a
	}
	goto k
e:
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(by) == 73696 {
		goto a
	}
	R = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	Fn1778(m, b+272, b+48, b+32, 132808088)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if D&-129 == 67 {
		goto a
	}
	if D < 6 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ap = 0
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(bz) != ap) == ap {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn1787(m, b+240, b+16, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
p:
	if Q == 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	bp = Fn3682(m, b+64)
	a = m.M
	if bp == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, h, G, at, H, au, av, I, aw, ax, p, J, ay, az, K, aA int64
	var aB, aC, L, aD, aE, aF, aG, aH, N, O, aI, aJ, P, e, Q, R int64
	var aK, aL, aM, aN int64
	var aO, b, u, aP, c, i, v, w, f, S, T, U, V, q, W, aQ int32
	var aR, X, Y, j, x, aS, Z, aT, aa, y, z, r, ab, ac, ad, s int32
	var A, t, aU, ae, k, af, ag, aV, ah, ai, aW, aj, B, aX, aY, ak int32
	var C, al, am, l, an, aZ, a0, D, E, F, a1, ao, a2, g, ap, aq int32
	var ar, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var n, d, as, bc float64
	o = 0
	aO = m.G0
	b = aO - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	u = Fn1862(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(u)
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	Fn1534(m, b+432, b+256)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	i = c + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v * 20
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = w + f
	if base.I32_wrap_i64(h) != 5 {
		goto h
	}
	if w < 1 {
		goto b
	}
	T = base.I32_trunc_sat_f64_u(n)
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto i
	}
	V = U
j:
	q = f
k:
	W = c + q
	aQ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if aQ != V {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	if aR&255 == 5 {
		g = q
		goto c
	}
l:
	X = q + 20
	if X < S {
		q = X
		goto k
	}
b:
	a3 = Fn1862(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(a3)
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	Fn1879(m, b+432, b+160, b+144)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto m
	}
	a6 = Fn1862(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(a6)
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn1760(m, b+368, b+128, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
d:
	m.G0 = b + 448
	return
m:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	O = 4676761713628938240
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn1711(m, b+368, b+96, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	R = 4679807360837877760
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	Fn1517(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Fn3694(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if g == 0 {
		goto b
	}
	ap = c + g
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	if aq&1 != 0 {
		goto b
	}
	ar = int32(uint32(aq) >> 8)
	p = base.I64_extend_i32_u(ar)
	as = *(*float64)(unsafe.Add(a, uint32(ap)+8))
	if ar != 58 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	Fn3786(m, b+432, b+176)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	goto d
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Y&8 != 0 {
		goto o
	}
	if w < 1 {
		goto b
	}
	j = f
p:
	x = c + j
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if aS != l2 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Z == base.I32_trunc_sat_f64_u(n) {
		g = j
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(x+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	aT = Fn3789(m, b+208, b+192)
	a = m.M
	if aT != 0 {
		g = j
		goto c
	}
q:
	aa = j + 20
	if aa < S {
		j = aa
		goto p
	}
	goto b
i:
	V = T
	goto j
o:
	if Y&32 == 0 {
		goto r
	}
	y = c + f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	r = z & 31
	ab = int32(1) << (uint(z) % 32)
	if ab < 16 {
		s = 0
		goto e
	}
	if 15 < uint32(r) {
		goto s
	}
	d = base.F64_convert_i32_u(int32(5) << (uint(r) % 32))
t:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	s = base.I32_trunc_sat_f64_s(d)
e:
	A = int32(int64(y) + int64(int32(20)<<(uint(z)%32)))
	if s == 0 {
		goto u
	}
	base.MemoryFill(m, A, int32(0), s)
u:
	if v < 1 {
		goto v
	}
	t = 0
w:
	aU = *(*int32)(unsafe.Add(a, uint32(y+t*20)))
	ae = aU
x:
	k = ae & int32(int64(int32(2)<<(uint(r)%32))+int64(int32(-1)))
	if ab < 32769 {
		goto y
	}
	af = 2
	ag = A + int32(uint32(k)>>(uint(af)%32))*20 + k<<(uint(af)%32)&12
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aV != 0 {
		goto g
	}
	ah = t + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	B = ah
z:
	if B != v {
		t = B
		goto w
	}
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	aY = aX & 223
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(aY)
r:
	ak = c + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	al = int32(int64(ak) + int64(int32(20)<<(uint(C)%32)))
	am = l2
A:
	l = am & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if int32(1)<<(uint(C)%32) < 32769 {
		goto B
	}
	an = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(al+int32(uint32(l)>>(uint(an)%32))*20+l<<(uint(an)%32)&12)))
	D = aZ
C:
	if D == 0 {
		goto b
	}
	E = f + -20 + D*20
	F = c + E
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a1 != l2 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ao == base.I32_trunc_sat_f64_u(n) {
		g = E
		goto c
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(F)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	a2 = Fn3789(m, b+240, b+224)
	a = m.M
	if a2 != 0 {
		g = E
		goto c
	}
D:
	am = l + 1
	goto A
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto E
	}
	ac = 2147483647
F:
	if base.F64_ne(d, d) != 0 {
		goto G
	}
	ad = ac
H:
	s = ad
	goto e
s:
	d = base.F64_convert_i32_s(int32(10) << (uint(r) % 32))
	goto t
E:
	ac = -2147483648
	goto F
G:
	ad = 0
	goto H
I:
	aj = t + 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aj)
	B = aj
	goto z
g:
	ae = k + 1
	goto x
y:
	ai = A + k>>3*20 + k<<1&14
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if aW == 0 {
		goto I
	}
	goto g
B:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+l>>3*20+l<<1&14))))
	D = a0
	goto C
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	goto d
}
func Fn2150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, e, q, V, W, r, X, s, f, t, n, Y, Z, aa, u int64
	var v, w, ab, ac, x, g, y, z, A, B, h, C, D, E, ad, ae int64
	var af, ag, ah, ai, aj, ak, F, i, G, H, I, J, K, al, am, an int64
	var ao int64
	var ap, b, j, L, c, aq, ar, as, N, O, at, o, au, av, aw, P int32
	var ax, k, ay, az, Q, aA, l, aB, aC, R, aD, aE, aF, aG, S int32
	var aH, aI, T, U, aJ float64
	d = 0
	ap = m.G0
	b = ap - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = base.I32_trunc_sat_f64_u(aH)
	c = j + L
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aq) < 3 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ar) {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
a:
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	aI = *(*float64)(unsafe.Add(a, uint32(b)+288))
	O = base.I32_trunc_sat_f64_u(aI)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Fn1682(m, b+272, b+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	o = j + O
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(au) < 3 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 2 < uint32(av) {
		goto l
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	if 1 < uint64(n+-1) {
		goto m
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto g
	}
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 4 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(ay) {
		goto o
	}
n:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	l = k
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	if uint32(l) < 5 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aB) {
		goto q
	}
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn2117(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aE) < 5 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aF) {
		goto s
	}
r:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn3800(m, b+224, b+32, b+16)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Fn3773(m, base.I32_trunc_sat_f64_u(aJ), 4, b)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
t:
	m.G0 = b + 320
	return
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+as)+16))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
		goto a
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
		goto a
	}
	if e&4398046511104 != 0 {
		N = b + 192
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto a
f:
	return
l:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aw)+16))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		P = b + 192
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
g:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn3773(m, L, 0, b+112)
	a = m.M
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto t
m:
	if n == 0 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ax = Fn3682(m, b+128)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+az)+24))
	if g == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
		l = k
		goto c
	}
	if g&4398046511104 != 0 {
		Q = b + 192
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		aA = *(*int32)(unsafe.Add(a, uint32(c)))
		l = aA
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	l = k
	goto c
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aC)+32))
	if h == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		R = b + 192
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aG)+32))
	if i == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		S = b + 192
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, Y, Z, w, d, x, y, z, aa, ab, ac, ad, A, ae, af, ag int64
	var e, B, C, ah, ai, aj, ak, D, al, am, an, ao, f, E, ap, aq int64
	var ar, as, F, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, b, aF, aG, G, c, H, aH, aI, aJ, p, aK, aL, aM, I, aN int32
	var j, aO, aP, q, k, aQ, aR, aS, aT, l, r, J, K, aU, s, t int32
	var L, N, aV, aW, O, P, u, n, aX, aY, aZ, a0, i, a1, Q, o int32
	var R, a2, v, a3, a4, a5, S, T, a6, a7, U, a8, a9, ba, bb, bc int32
	var bd int32
	var be, bf, bg, V, W, bh, bi, X, bj, bk, bl, h float64
	g = 0
	aE = m.G0
	b = aE - 416
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 11 {
		goto i
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	Fn1572(m, b+400, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	be = *(*float64)(unsafe.Add(a, uint32(b)+400))
	G = base.I32_trunc_sat_f64_u(be)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = c + base.I32_trunc_sat_f64_u(bf)
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_sub(base.F64_convert_i32_u(aI), base.F64_convert_i32_s(aJ))
	p = c + G
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aK) < 2 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 < uint32(aL) {
		goto k
	}
j:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	aN = Fn3801(m, b+240, b+224)
	a = m.M
	if 0 < aN {
		goto l
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	bg = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = c + base.I32_trunc_sat_f64_u(bg)
	aO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	q = aO
	k = aP
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ == k {
		l = q
		r = k
		goto n
	}
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(k)
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	aR = Fn2124(m, b+48, b+32, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	l = aR
	r = aT
n:
	V = float64(1)
	J = c + r
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K <= l {
		h = V
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	s = c + (aU + l<<3)
	t = l
o:
	e = *(*int64)(unsafe.Add(a, uint32(s)))
	if e != -1 {
		goto p
	}
	L = t + 1
	if K != L {
		s = s + 8
		t = L
		goto o
	}
	h = V
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 416
	return
i:
	Fn3696(m, 42, 58944)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = *(*int64)(unsafe.Add(a, uint32(c+aM)+8))
	if d == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
		goto c
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
		goto c
	}
	if d&4398046511104 != 0 {
		I = b + 400
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
q:
	Fn3696(m, 42, 54920)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn1571(m, b+400, b+208)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	bi = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bi))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[5]))))
	u = O * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(aX) <= uint32(n) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = n + P
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	aZ = 72
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(n)>>4)))) = uint8(aZ)
	i = n
s:
	a1 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	o = Q + i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	R = i + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, Q+R, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(i)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Fn1573(m, b+400, b+192, b+176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = float64(1)
	bj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(bj, float64(0)) != 0 {
		h = X
		goto b
	}
	v = c + i
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a3 == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a4 == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+a5)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	if ao != 11 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bk))+8))
	if T == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	a6 = Fn2102(m, b+160)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(a6)
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	U = Fn2103(m, b+144, b+128, b+112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if U == -1 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+T+U<<2)))
	if a9 != 0 {
		goto g
	}
f:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	Fn1573(m, b+400, b+80, b+64)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ne(bl, float64(0)) != 0 {
		goto t
	}
	h = X
	goto b
p:
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2176(m, b+400, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = float64(0)
	bh = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_eq(bh, W) != 0 {
		q = t + 1
		k = r
		goto m
	}
	h = W
	goto b
v:
	if e&4398046511104 != 0 {
		N = b + 400
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto h
r:
	a0 = Fn3698(m, P, 72)
	a = m.M
	i = a0
	goto s
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	Fn2174(m, b+400, b+96)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = float64(0)
	goto b
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	goto e
u:
	if f&4398046511104 != 0 {
		S = b + 400
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
	goto g
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, r, s, k, g, I, J, K, L, e, N, t, h int32
	var u, O, f, P, v, Q, R, S, l, w, x, T, U, V, W, X int32
	var Y, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var d, z, A, an, ao, ap, aq, ar, i, as, at, au, av, n, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, o, aF, aG, aH, aI, B, aJ, aK, aL int64
	var aM, aN, C, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var D, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var a9, ba, j, bb, bc, c, bd, p, be, q, E, bf float64
	F = m.G0
	b = F - 4560
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+432)) < 131073 {
		goto e
	}
	Fn1428(m, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[5]))))
	k = r * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	if uint32(I) <= uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6]))) = g + s
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = 72
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(g)>>4)))) = uint8(K)
	e = g
m:
	N = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	h = t + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	u = e + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	base.MemoryFill(m, t+u, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	O = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e+f))) = O
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 195 {
		goto f
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = f + base.I32_trunc_sat_f64_u(a9)
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if Q < 1 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	j = base.F64_convert_i32_u(R)
	i = 1
n:
	bb = *(*float64)(unsafe.Add(a, uint32(l0)))
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = f + base.I32_trunc_sat_f64_u(bc)
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = base.I32_wrap_i64(i)
	c = float64(0)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = c
	if w != 72 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	p = base.F64_convert_i32_u(T)
	n = 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = p
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aw != 1 {
		goto g
	}
	if n != 1 {
		goto g
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_lt(be, p) != 0 {
		goto h
	}
r:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aZ
	Fn2471(m, b+400, b+256, b+240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bf = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 33030144 <= uint32(b+2512) {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+2512)) < 131073 {
		goto i
	}
	Fn1428(m, b+2512)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = D
	if a0 != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	ak = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bf))))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ak)
j:
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	Fn2467(m, b+2480, b+208, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = b + 4560
		return
	}
a:
	return
l:
	L = Fn3698(m, s, 72)
	a = m.M
	e = L
	goto m
f:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn2463(m, b+2512, b+336, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	j = ba
	i = ar
	goto n
p:
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn2466(m, b+2512, b+304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	p = bd
	n = av
	goto q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	if w != 195 {
		goto c
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(c, base.F64_convert_i32_s(X)) == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(c))+4)))
	E = base.F64_convert_i32_u(Y)
t:
	if i != 1 {
		goto b
	}
	if base.F64_eq(E, j) != 0 {
		goto d
	}
b:
	c = base.F64_add(c, float64(1))
	goto o
g:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	V = Fn3802(m, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto r
	}
	goto h
d:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	Fn2468(m, b+352, b+96, b+80, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2512) {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+2512)) < 131073 {
		goto k
	}
	Fn1428(m, b+2512)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
k:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = C
	if as != 72 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(bb))))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ae)
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn2467(m, b+2480, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(c, float64(1))
	goto b
w:
	y = base.I32_wrap_i64(o)
	if y&-129 != 67 {
		goto x
	}
	if x&-129 == 67 {
		goto y
	}
x:
	if y != x {
		goto b
	}
	if base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(j) {
		goto d
	}
	goto b
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aE
	Fn2463(m, b+2512, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = j
	if o != 1 {
		goto w
	}
	E = q
	goto t
y:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aa = Fn3789(m, b+128, b+112)
	a = m.M
	if aa == 0 {
		goto b
	}
	goto d
u:
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	Fn2466(m, b+2496, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	Fn2466(m, b+2496, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn2317(m *base.Module, l0 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, C, f, D, E, x, g, af, ag, ah int32
	var h, y, F, G, z, i, ai, aj, ak, d, j, H, al, am, an, ao int32
	var I, J, K, L, A, k, ap, aq, ar, l, n, N, O, P, Q, B int32
	var o, as, at, au, p, e, R, av, aw, ax, ay int32
	var c, az, aA, aB, aC, q, aD, S, T, aE, aF, aG, aH, aI, aJ, r int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, U, s, t, u, a2, a3, a4, a5, a6, a7, V, W, v, w int64
	var X, Y, a8, a9 int64
	var ba float64
	Z = m.G0
	b = Z - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+704)) < 131073 {
		goto b
	}
	Fn1428(m, b+704)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	az = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	Fn2476(m, b+688, b+432, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	Fn2474(m, l0, b+400)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	if q == 0 {
		goto c
	}
	if q != 7 {
		goto d
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto c
	}
d:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	T = 4690666962307514368
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	Fn2269(m, b+672, b+384, b+368)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 4607182418800017408
	if base.I32_wrap_i64(q) != 72 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[5]))))
	x = f * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	af = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(af) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = g + E
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(g)>>4)))) = uint8(D)
	h = g
g:
	y = C + h
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	F = 72
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[5]))))
	z = f * 12
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(ai) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = i + G
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(i)>>4)))) = uint8(F)
	d = i
i:
	j = C + d
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d + 16
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	aG = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	Fn3770(m, d, H, b+272)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aJ
	Fn3770(m, d, 1, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(d)
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	Fn1936(m, b+592, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao != 72 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	A = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(ap) <= uint32(k) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = k + L
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(k)>>4)))) = uint8(K)
	l = k
m:
	n = I + l
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -536561673951696
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	N = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(N)%32))+uint32(_consts[5]))))
	B = O * 12
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(as) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = o + Q
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(o)>>4)))) = uint8(P)
	p = o
o:
	e = I + p
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = -536561673951696
	U = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 3
	R = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + R
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(p)
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn1936(m, b+592, b+64, b+48, b+32, b+R, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
p:
	m.G0 = b + 2752
	return
a:
	return
c:
	Fn3696(m, 42, 371496)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	Fn3808(m, b+640, b+352, 495640, 1720888)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn2470(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
f:
	ah = Fn3698(m, E, D)
	a = m.M
	h = ah
	goto g
h:
	ak = Fn3698(m, G, F)
	a = m.M
	d = ak
	goto i
k:
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	Fn3808(m, b+592, b+160, 495640, 1720960)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = W
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Y = 4690666962307514368
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn3635(m, b+592, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto p
l:
	ar = Fn3698(m, L, K)
	a = m.M
	l = ar
	goto m
n:
	au = Fn3698(m, Q, P)
	a = m.M
	p = au
	goto o
}
func Fn2318(m *base.Module, l0 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, C, f, D, E, x, g, ae, af, ag, h int32
	var y, F, G, z, i, ah, ai, aj, d, j, H, ak, al, am, an, I int32
	var J, K, L, A, k, ao, ap, aq, l, n, N, O, P, Q, B, o int32
	var ar, as, at, p, e, R, au, av, aw, ax int32
	var c, ay, az, q, aA, S, T, aB, aC, aD, aE, aF, aG, r, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var U, s, t, u, aZ, a0, a1, a2, a3, a4, V, W, v, w, X, Y int64
	var a5, a6 int64
	var a7 float64
	Z = m.G0
	b = Z - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+720)) < 131073 {
		goto b
	}
	Fn1428(m, b+720)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	ay = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	Fn1931(m, l0, b+432, b+416, b+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	if q == 0 {
		goto c
	}
	if q != 7 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto c
	}
d:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	T = 4690171494880247808
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	aB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = S
	Fn2269(m, b+688, b+384, b+368)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4607182418800017408
	if base.I32_wrap_i64(q) != 72 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	D = 72
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[5]))))
	x = f * 12
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(ae) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = g + E
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(g)>>4)))) = uint8(D)
	h = g
g:
	y = C + h
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	F = 72
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[5]))))
	z = f * 12
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(ah) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = i + G
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(i)>>4)))) = uint8(F)
	d = i
i:
	j = C + d
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d + 16
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn3770(m, d, H, b+272)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aG
	Fn3770(m, d, 1, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(d)
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	Fn1936(m, b+592, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an != 72 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[5]))))
	A = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(ao) <= uint32(k) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = k + L
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(k)>>4)))) = uint8(K)
	l = k
m:
	n = I + l
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -536561673980536
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	N = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	P = 72
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(N)%32))+uint32(_consts[5]))))
	B = O * 12
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	if uint32(ar) <= uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6]))) = o + Q
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(o)>>4)))) = uint8(P)
	p = o
o:
	e = I + p
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = -536561673980536
	U = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 3
	R = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + R
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(p)
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn1936(m, b+704, b+64, b+48, b+32, b+R, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
p:
	m.G0 = b + 2768
	return
a:
	return
c:
	Fn3696(m, 42, 371496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	Fn3808(m, b+656, b+352, 495640, 1721032)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn2470(m, b+592, b+336, b+320, b+304, b+288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
f:
	ag = Fn3698(m, E, D)
	a = m.M
	h = ag
	goto g
h:
	aj = Fn3698(m, G, F)
	a = m.M
	d = aj
	goto i
k:
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	Fn3808(m, b+592, b+160, 495640, 1721104)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Y = 4690171494880247808
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn3635(m, b+704, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto p
l:
	aq = Fn3698(m, L, K)
	a = m.M
	l = aq
	goto m
n:
	at = Fn3698(m, Q, P)
	a = m.M
	p = at
	goto o
}
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var F, a, G, H, n, I, J, K, L, N, O, P, o, p, q, c int32
	var r, g, Q, R, S, s, T, U, V, W, X, Y, t, Z int32
	var e, aa, ab, ac, ad, ae, af, u, ag, ah, ai, aj, v, ak, al, w int64
	var h, am, x, y, an, ao, ap, aq, ar, i, as, at, d, au, j, z int64
	var av, aw, k, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, A, B, aR, aS, aT, aU, aV, aW int64
	var C, D, aX, aY, aZ, f, a0, a1, E, a2, l, a3 float64
	_ = O
	F = m.G0
	a = F - 2512
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(G-(a+448)) < 131073 {
		goto e
	}
	Fn1428(m, a+448)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ab
	n = *(*int32)(unsafe.Add(b, _consts[0]))
n:
	ac = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = af
	Fn2250(m, a+368, a+304, a+288)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(u+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+368))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto f
	}
g:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = v
	ak = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = al
	w = 4690118580883161088
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = v
	Fn2477(m, a+416, a+256, a+240)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	am = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = am
	if h == 1 {
		goto p
	}
	if base.I32_wrap_i64(h) == 1 {
		goto h
	}
q:
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4611686018427387904
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = y
	an = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if an != y {
		goto r
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+416))
	if base.F64_ge(aY, float64(2)) != 0 {
		goto i
	}
c:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = A
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = B
	aR = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	aT = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aU
	Fn2468(m, a+2496, a+32, a+16, a)
	b = m.M
	Z = m.ExcPending
	if Z == 0 {
		aV = *(*int64)(unsafe.Add(b, uint32(a)+2504))
		*(*int64)(unsafe.Add(b, uint32(a)+440)) = aV
		aW = *(*int64)(unsafe.Add(b, uint32(a)+2496))
		*(*int64)(unsafe.Add(b, uint32(a)+432)) = aW
		goto n
	}
a:
	return
j:
	m.G0 = a + 2512
	return
f:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aj
	goto j
o:
	if u == 0 {
		goto g
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ah
	J = Fn3682(m, a+272)
	b = m.M
	if J == 0 {
		goto g
	}
	goto f
h:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	goto j
p:
	aX = *(*float64)(unsafe.Add(b, uint32(a)+400))
	if base.F64_ne(aX, float64(-1)) != 0 {
		goto q
	}
	goto h
i:
	i = *(*int64)(unsafe.Add(b, uint32(a)+424))
	O = base.B2i32(i == 1)
	if i == 1 {
		o = a + 416
		goto s
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = at
	Fn1524(m, a+2496, a+192)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = a + 2496
s:
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 1
	aZ = *(*float64)(unsafe.Add(b, uint32(o)))
	f = base.F64_add(aZ, float64(-2))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = f
	p = *(*int32)(unsafe.Add(b, uint32(a)+440))
	if p != 72 {
		goto t
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto k
	}
	c = base.I32_trunc_sat_f64_u(f)
u:
	if 2147483646 < uint32(c) {
		goto l
	}
	if base.F64_ne(f, base.F64_convert_i32_u(c)) != 0 {
		goto l
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+432))
	r = base.I32_trunc_sat_f64_u(a0)
	g = n + r
	Q = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(Q) <= uint32(c) {
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if uint32(R) <= uint32(c) {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)+4))
	d = *(*int64)(unsafe.Add(b, uint32(n+S+c<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto v
	}
	k = 1
	l = base.F64_reinterpret_i64(d)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = l
d:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aO
	X = Fn3788(m, a+64, 371072, 1)
	b = m.M
	if X == 0 {
		goto c
	}
	if i == 1 {
		t = a + 416
		goto w
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aQ
	Fn1524(m, a+2496, a+48)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = a + 2496
w:
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 1
	a3 = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_add(a3, float64(-2))
	goto c
r:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ar
	L = Fn3802(m, a+224, a+208)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 1 < uint32(L) {
		goto c
	}
	goto i
t:
	if p&-129 != 67 {
		goto x
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aE
	Fn1680(m, a+2496, a+144, a+128)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aG
	goto d
k:
	if base.F64_gt(f, float64(0)) != 0 {
		goto y
	}
	q = 0
z:
	c = q
	goto u
y:
	q = -1
	goto z
l:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aA
	Fn2472(m, a+384, a+112, a+96)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = base.F64_convert_i32_u(r)
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	av = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	Fn2158(m, a+2496, a+80, c)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	k = aw
	l = a2
	goto m
v:
	if d&4398046511104 == 0 {
		goto A
	}
	s = a + 2496
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	au = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	j = au
	E = a1
B:
	if base.I32_wrap_i64(j) != 0 {
		k = j
		l = E
		goto m
	}
	goto b
A:
	j = int64(uint64(d)>>43) & 255
	E = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto B
x:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aK
	Fn2472(m, a+2496, a+176, a+160)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aM
	goto d
}
func Fn3791(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, eE, b, o, az, bs, f, bt, bu, bv, bw, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, u, aA, aB, bN int32
	var bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, p, q, r, S int32
	var P, aC, bZ, b0, aD, b1, aE, b2, aF, b3, aG, T, aH, aI, aJ, v int32
	var aK, aL, aM, b4, b5, b6, aN, b7, b8, b9, w, U, V, W, ca, cb int32
	var cc, cd, aO, ce, cf, cg, ch, ci, cj, ck, X int32
	var aP, cl, Y, Q, e, h, cm, x, cn, co, Z, cp, cq, cr, cs, ct int64
	var i, cu, y, cv, cw, aa, cx, cy, cz, cA, cB, cC, eF, aQ, eG, ab int64
	var cD, aR, aS, cE, s, z, cF, cG, ac, cH, cI, cJ, cK, cL, cM, A int64
	var cN, cO, ad, cP, cQ, cR, cS, cT, cU, eH, aT, eI, ae, cV, aU, aV int64
	var cW, t, B, cX, cY, af, cZ, c0, c1, c2, c3, c4, C, c5, c6, ag int64
	var c7, c8, c9, da, db, dc, eJ, aW, eK, ah, dd, aX, aY, ai, aj, ak int64
	var eL, de, df, dg, eM, eN, dh, di, dj, eO, eP, dk, dl, dm, eQ, j int64
	var dn, D, do, dp, al, dq, dr, ds, dt, du, k, dv, E, dw, dx, am int64
	var dy, dz, dA, dB, dC, dD, eR, aZ, eS, an, dE, a0, a1, dF, F, G int64
	var dG, dH, ao, dI, dJ, dK, dL, dM, dN, H, dO, dP, ap, dQ, dR, dS int64
	var dT, dU, dV, eT, a2, eU, aq, dW, a3, a4, dX, I, J, dY, dZ, ar int64
	var d0, d1, d2, d3, d4, d5, K, d6, d7, as, d8, d9, ea, eb, ec, ed int64
	var eV, a5, eW, at, ee, a6, a7, a8, a9, ba, ef, l, g, n, L, R int64
	var bb, eg, eh, ei, ej, bc, bd, be, ek, bf, N, bg, bh, au, el, em int64
	var av, bi, en, bj, aw, eo, bk, ep, eq, ax, O, er, es, et, eu, bl int64
	var ev, bm, ew, ex, ey, bn, ez, bo, bp, bq, eA, eB, br, eC, eD int64
	ay = 0
	eE = m.G0
	b = eE - 288
	m.G0 = b
	aP = base.I64_reinterpret_f64(l0)
	o = base.I32_wrap_i64(int64(uint64(aP)>>52)) & 2047
	if 2045 < uint32(o+-1) {
		X = ay
		goto b
	}
	cl = aP & 4503599627370495
	az = base.B2i32(cl != 0) | base.B2i32(uint32(o) < 2)
	Y = aP & 1
	bs = o + -1077
	Q = cl << 2
	e = Q | 18014398509481984
	if uint32(o) < 1077 {
		goto k
	}
	f = int32(uint32(bs*78913)>>18) - base.B2i32(1080 < uint32(o))
	if 31 < uint32(f) {
		X = ay
		goto b
	}
	bt = b + 128
	bu = f << 4
	h = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[77])))
	cm = 0
	x = 32
	cn = int64(uint64(e) >> (uint(x) % 64))
	co = int64(uint64(h) >> (uint(x) % 64))
	Z = 4294967295
	cp = e & Z
	cq = h & Z
	cr = cp * cq
	cs = int64(uint64(cr)>>(uint(x)%64)) + cp*co
	ct = cs&Z + cn*cq
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = cm*h + cm*e + cn*co + int64(uint64(cs)>>(uint(x)%64)) + int64(uint64(ct)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(bt))) = ct<<(uint(x)%64) | cr&Z
	bv = b + 112
	i = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[78])))
	cu = 0
	y = 32
	cv = int64(uint64(e) >> (uint(y) % 64))
	cw = int64(uint64(i) >> (uint(y) % 64))
	aa = 4294967295
	cx = e & aa
	cy = i & aa
	cz = cx * cy
	cA = int64(uint64(cz)>>(uint(y)%64)) + cx*cw
	cB = cA&aa + cv*cy
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = cu*i + cu*e + cv*cw + int64(uint64(cA)>>(uint(y)%64)) + int64(uint64(cB)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(bv))) = cB<<(uint(y)%64) | cz&aa
	bw = b + 96
	cC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	aQ = cC + eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ab = eG + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(cC)))
	c = f - o + int32(uint32(f*1217359)>>19) + 1138
	if c <= 63 {
		goto l
	}
	aR = int64(uint64(ab) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aS = 0
d:
	*(*int64)(unsafe.Add(a, uint32(bw))) = aR
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = aS
	bx = b + 80
	cE = 0
	s = Q | 18014398509481986
	z = 32
	cF = int64(uint64(s) >> (uint(z) % 64))
	cG = int64(uint64(h) >> (uint(z) % 64))
	ac = 4294967295
	cH = s & ac
	cI = h & ac
	cJ = cH * cI
	cK = int64(uint64(cJ)>>(uint(z)%64)) + cH*cG
	cL = cK&ac + cF*cI
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = cE*h + cE*s + cF*cG + int64(uint64(cK)>>(uint(z)%64)) + int64(uint64(cL)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cL<<(uint(z)%64) | cJ&ac
	by = b + 64
	cM = 0
	A = 32
	cN = int64(uint64(s) >> (uint(A) % 64))
	cO = int64(uint64(i) >> (uint(A) % 64))
	ad = 4294967295
	cP = s & ad
	cQ = i & ad
	cR = cP * cQ
	cS = int64(uint64(cR)>>(uint(A)%64)) + cP*cO
	cT = cS&ad + cN*cQ
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = cM*i + cM*s + cN*cO + int64(uint64(cS)>>(uint(A)%64)) + int64(uint64(cT)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(by))) = cT<<(uint(A)%64) | cR&ad
	bz = b + 48
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aT = cU + eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = eI + base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(cU)))
	if c <= 63 {
		goto m
	}
	aU = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aV = 0
e:
	*(*int64)(unsafe.Add(a, uint32(bz))) = aU
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = aV
	bA = b + 32
	cW = 0
	t = Q - base.I64_extend_i32_u(az) + 18014398509481983
	B = 32
	cX = int64(uint64(t) >> (uint(B) % 64))
	cY = int64(uint64(h) >> (uint(B) % 64))
	af = 4294967295
	cZ = t & af
	c0 = h & af
	c1 = cZ * c0
	c2 = int64(uint64(c1)>>(uint(B)%64)) + cZ*cY
	c3 = c2&af + cX*c0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = cW*h + cW*t + cX*cY + int64(uint64(c2)>>(uint(B)%64)) + int64(uint64(c3)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(bA))) = c3<<(uint(B)%64) | c1&af
	bB = b + 16
	c4 = 0
	C = 32
	c5 = int64(uint64(t) >> (uint(C) % 64))
	c6 = int64(uint64(i) >> (uint(C) % 64))
	ag = 4294967295
	c7 = t & ag
	c8 = i & ag
	c9 = c7 * c8
	da = int64(uint64(c9)>>(uint(C)%64)) + c7*c6
	db = da&ag + c5*c8
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = c4*i + c4*t + c5*c6 + int64(uint64(da)>>(uint(C)%64)) + int64(uint64(db)>>(uint(C)%64))
	*(*int64)(unsafe.Add(a, uint32(bB))) = db<<(uint(C)%64) | c9&ag
	dc = *(*int64)(unsafe.Add(a, uint32(b)+40))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aW = dc + eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ah = eK + base.I64_extend_i32_u(base.B2i32(uint64(aW) < uint64(dc)))
	if c <= 63 {
		goto n
	}
	aX = int64(uint64(ah) >> (uint(base.I64_extend_i32_u(c)) % 64))
	aY = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= 21 {
		goto o
	}
	l = ak
	g = aj
	p = 0
	q = 0
	r = f
	n = ai
a:
	if p != 0 {
		L = l
		R = g
		S = p
		P = q
		aC = r
		bb = n
		goto g
	}
	if q == 0 {
		goto p
	}
	L = l
	R = g
	S = p
	P = q
	aC = r
	bb = n
g:
	eg = 10
	eh = base.I64_div_u_s(bb, eg)
	ei = base.I64_div_u_s(L, eg)
	if uint64(eh) <= uint64(ei) {
		goto q
	}
	bZ = 0
	aD = bZ
	bc = L
	aE = bZ
	be = R
	aF = S
	aG = P
	bf = eh
	bg = ei
	b0 = aD
	ej = bc
	b1 = aE
	bd = be
	b2 = aF
	b3 = aG
	ek = bf
	N = bg
r:
	if b0 != 0 {
		goto s
	}
	T = b3
t:
	if base.I32_wrap_i64(ej+N*4294967286) != 0 {
		goto u
	}
	aH = b2
v:
	aI = b1 + 1
	bh = 10
	au = base.I64_div_u_s(bd, bh)
	aJ = base.I32_wrap_i64(bd + au*4294967286)
	el = base.I64_div_u_s(ek, bh)
	em = base.I64_div_u_s(N, bh)
	if uint64(em) < uint64(el) {
		aD = aJ
		bc = N
		aE = aI
		be = au
		aF = aH
		aG = T
		bf = el
		bg = em
		b0 = aD
		ej = bc
		b1 = aE
		bd = be
		b2 = aF
		b3 = aG
		ek = bf
		N = bg
		goto r
	}
	if aH == 0 {
		goto w
	}
	av = N
	aK = aI
	bi = au
	aL = T
	aM = aJ
x:
	en = base.I64_div_u_s(av, int64(10))
	if base.I32_wrap_i64(en*4294967286+av) == 0 {
		goto y
	}
	w = aM
	ax = av
	U = aK
	O = bi
	V = aL
	W = 1
c:
	if O&1 == 0 {
		goto z
	}
	ca = 5
A:
	if w == 5 {
		goto B
	}
	cb = w
C:
	if V != 0 {
		goto D
	}
	cc = w
E:
	ci = (base.I32_wrap_i64(Y)|(W^-1))&base.B2i32(O == ax) | base.B2i32(4 < uint32(cc))
	cj = U
	eD = O
	ck = aC
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + ck
	*(*int64)(unsafe.Add(a, uint32(l1))) = eD + base.I64_extend_i32_u(ci)&1
	X = 1
b:
	m.G0 = b + 288
	return X
p:
	er = 100
	es = base.I64_div_u_s(n, er)
	et = base.I64_div_u_s(l, er)
	if uint64(et) < uint64(es) {
		goto G
	}
	cd = 0
	bl = g
	aO = 0
	ev = n
	bm = l
H:
	ew = 10
	ex = base.I64_div_u_s(ev, ew)
	ey = base.I64_div_u_s(bm, ew)
	if uint64(ex) <= uint64(ey) {
		cg = cd
		br = bl
		ch = aO
		eC = bm
		goto I
	}
	bn = bl
	ce = aO
	ez = ex
	bo = ey
J:
	cf = ce + 1
	bp = 10
	bq = base.I64_div_u_s(bn, bp)
	eA = base.I64_div_u_s(ez, bp)
	eB = base.I64_div_u_s(bo, bp)
	if uint64(eB) < uint64(eA) {
		bn = bq
		ce = cf
		ez = eA
		bo = eB
		goto J
	}
	cg = base.B2i32(4 < uint64(bq*-10+bn))
	br = bq
	ch = cf
	eC = bo
I:
	ci = base.B2i32(br == eC) | cg
	cj = ch
	eD = br
	ck = r
	goto F
k:
	bM = 1077 - o
	u = int32(uint32(bM*732923)>>20) - base.B2i32(o != 1076)
	aA = bM - u
	if 63 < aA {
		X = ay
		goto b
	}
	aB = u + bs
	bN = b + 272
	bO = aA << 4
	j = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[75])))
	dn = 0
	D = 32
	do = int64(uint64(e) >> (uint(D) % 64))
	dp = int64(uint64(j) >> (uint(D) % 64))
	al = 4294967295
	dq = e & al
	dr = j & al
	ds = dq * dr
	dt = int64(uint64(ds)>>(uint(D)%64)) + dq*dp
	du = dt&al + do*dr
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = dn*j + dn*e + do*dp + int64(uint64(dt)>>(uint(D)%64)) + int64(uint64(du)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(bN))) = du<<(uint(D)%64) | ds&al
	bP = b + 256
	k = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[76])))
	dv = 0
	E = 32
	dw = int64(uint64(e) >> (uint(E) % 64))
	dx = int64(uint64(k) >> (uint(E) % 64))
	am = 4294967295
	dy = e & am
	dz = k & am
	dA = dy * dz
	dB = int64(uint64(dA)>>(uint(E)%64)) + dy*dx
	dC = dB&am + dw*dz
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = dv*k + dv*e + dw*dx + int64(uint64(dB)>>(uint(E)%64)) + int64(uint64(dC)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bP))) = dC<<(uint(E)%64) | dA&am
	bQ = b + 240
	dD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	aZ = dD + eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	an = eS + base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(dD)))
	d = u - aA*1217359>>19 + 60
	if d <= 63 {
		goto K
	}
	a0 = int64(uint64(an) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a1 = 0
h:
	*(*int64)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = a1
	bR = b + 224
	dF = 0
	F = Q | 18014398509481986
	G = 32
	dG = int64(uint64(F) >> (uint(G) % 64))
	dH = int64(uint64(j) >> (uint(G) % 64))
	ao = 4294967295
	dI = F & ao
	dJ = j & ao
	dK = dI * dJ
	dL = int64(uint64(dK)>>(uint(G)%64)) + dI*dH
	dM = dL&ao + dG*dJ
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = dF*j + dF*F + dG*dH + int64(uint64(dL)>>(uint(G)%64)) + int64(uint64(dM)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(bR))) = dM<<(uint(G)%64) | dK&ao
	bS = b + 208
	dN = 0
	H = 32
	dO = int64(uint64(F) >> (uint(H) % 64))
	dP = int64(uint64(k) >> (uint(H) % 64))
	ap = 4294967295
	dQ = F & ap
	dR = k & ap
	dS = dQ * dR
	dT = int64(uint64(dS)>>(uint(H)%64)) + dQ*dP
	dU = dT&ap + dO*dR
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = dN*k + dN*F + dO*dP + int64(uint64(dT)>>(uint(H)%64)) + int64(uint64(dU)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(bS))) = dU<<(uint(H)%64) | dS&ap
	bT = b + 192
	dV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a2 = dV + eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aq = eU + base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(dV)))
	if d <= 63 {
		goto L
	}
	a3 = int64(uint64(aq) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a4 = 0
i:
	*(*int64)(unsafe.Add(a, uint32(bT))) = a3
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = a4
	bU = b + 176
	dX = 0
	I = Q - base.I64_extend_i32_u(az) + 18014398509481983
	J = 32
	dY = int64(uint64(I) >> (uint(J) % 64))
	dZ = int64(uint64(j) >> (uint(J) % 64))
	ar = 4294967295
	d0 = I & ar
	d1 = j & ar
	d2 = d0 * d1
	d3 = int64(uint64(d2)>>(uint(J)%64)) + d0*dZ
	d4 = d3&ar + dY*d1
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dX*j + dX*I + dY*dZ + int64(uint64(d3)>>(uint(J)%64)) + int64(uint64(d4)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(bU))) = d4<<(uint(J)%64) | d2&ar
	bV = b + 160
	d5 = 0
	K = 32
	d6 = int64(uint64(I) >> (uint(K) % 64))
	d7 = int64(uint64(k) >> (uint(K) % 64))
	as = 4294967295
	d8 = I & as
	d9 = k & as
	ea = d8 * d9
	eb = int64(uint64(ea)>>(uint(K)%64)) + d8*d7
	ec = eb&as + d6*d9
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = d5*k + d5*I + d6*d7 + int64(uint64(eb)>>(uint(K)%64)) + int64(uint64(ec)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ec<<(uint(K)%64) | ea&as
	bW = b + 144
	ed = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	a5 = ed + eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	at = eW + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(ed)))
	if d <= 63 {
		goto M
	}
	a6 = int64(uint64(at) >> (uint(base.I64_extend_i32_u(d)) % 64))
	a7 = 0
j:
	*(*int64)(unsafe.Add(a, uint32(bW))) = a6
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = a7
	bX = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(bX) < uint32(u) {
		goto N
	}
	L = a8
	R = ba
	S = base.B2i32(Y == 0) & az
	P = bX
	aC = aB
	bb = a9 - Y
	goto g
l:
	if c == 0 {
		aR = aQ
		aS = ab
		goto d
	}
	cD = base.I64_extend_i32_u(c)
	aR = ab<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aQ)>>(uint(cD)%64))
	aS = int64(uint64(ab) >> (uint(cD) % 64))
	goto d
m:
	if c == 0 {
		aU = aT
		aV = ae
		goto e
	}
	cV = base.I64_extend_i32_u(c)
	aU = ae<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aT)>>(uint(cV)%64))
	aV = int64(uint64(ae) >> (uint(cV) % 64))
	goto e
n:
	if c == 0 {
		aX = aW
		aY = ah
		goto f
	}
	dd = base.I64_extend_i32_u(c)
	aX = ah<<(uint(base.I64_extend_i32_u(0-c))%64) | int64(uint64(aW)>>(uint(dd)%64))
	aY = int64(uint64(ah) >> (uint(dd) % 64))
	goto f
o:
	eL = base.I64_rem_u_s(e, int64(5))
	if eL != 0 {
		goto O
	}
	bC = 0
	de = e
P:
	bD = bC + 1
	df = 5
	dg = base.I64_div_u_s(de, df)
	eM = base.I64_rem_u_s(dg, df)
	if eM == 0 {
		bC = bD
		de = dg
		goto P
	}
	l = ak
	g = aj
	p = 0
	q = base.B2i32(uint32(f) <= uint32(bD))
	r = f
	n = ai
	goto a
O:
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	bE = 0
	eN = base.I64_rem_u_s(t, int64(5))
	if eN != 0 {
		bH = bE
		goto R
	}
	bF = 0
	dh = t
S:
	bG = bF + 1
	di = 5
	dj = base.I64_div_u_s(dh, di)
	eO = base.I64_rem_u_s(dj, di)
	if eO == 0 {
		bF = bG
		dh = dj
		goto S
	}
	bH = bG
R:
	l = ak
	g = aj
	p = base.B2i32(uint32(f) <= uint32(bH))
	q = bE
	r = f
	n = ai
	goto a
Q:
	bI = 0
	eP = base.I64_rem_u_s(s, int64(5))
	if eP != 0 {
		bL = bI
		goto T
	}
	bJ = 0
	dk = s
U:
	bK = bJ + 1
	dl = 5
	dm = base.I64_div_u_s(dk, dl)
	eQ = base.I64_rem_u_s(dm, dl)
	if eQ == 0 {
		bJ = bK
		dk = dm
		goto U
	}
	bL = bK
T:
	l = ak
	g = aj
	p = 0
	q = bI
	r = f
	n = ai - base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(bL)))
	goto a
K:
	if d == 0 {
		a0 = aZ
		a1 = an
		goto h
	}
	dE = base.I64_extend_i32_u(d)
	a0 = an<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(aZ)>>(uint(dE)%64))
	a1 = int64(uint64(an) >> (uint(dE) % 64))
	goto h
L:
	if d == 0 {
		a3 = a2
		a4 = aq
		goto i
	}
	dW = base.I64_extend_i32_u(d)
	a3 = aq<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a2)>>(uint(dW)%64))
	a4 = int64(uint64(aq) >> (uint(dW) % 64))
	goto i
M:
	if d == 0 {
		a6 = a5
		a7 = at
		goto j
	}
	ee = base.I64_extend_i32_u(d)
	a6 = at<<(uint(base.I64_extend_i32_u(0-d))%64) | int64(uint64(a5)>>(uint(ee)%64))
	a7 = int64(uint64(at) >> (uint(ee) % 64))
	goto j
N:
	bY = 0
	if !(uint32(u) <= 62) {
		l = a8
		g = ba
		p = bY
		q = 0
		r = aB
		n = a9
		goto a
	}
	ef = -1
	l = a8
	g = ba
	p = bY
	q = base.B2i32(e&(ef<<(uint(base.I64_extend_i32_u(u))%64)^ef) == 0)
	r = aB
	n = a9
	goto a
q:
	v = 0
	if S == v {
		w = v
		ax = L
		U = v
		O = R
		V = P
		W = v
		goto c
	}
	av = L
	aK = v
	bi = R
	aL = P
	aM = v
	goto x
s:
	T = 0
	goto t
u:
	aH = 0
	goto v
w:
	w = aJ
	ax = N
	U = aI
	O = au
	V = T
	W = 0
	goto c
y:
	b4 = aM
	b5 = aK
	bj = bi
	b6 = aL
	aw = en
V:
	if b4 != 0 {
		goto W
	}
	aN = b6
X:
	b7 = 1
	b8 = b5 + b7
	eo = 10
	bk = base.I64_div_u_s(bj, eo)
	ep = 4294967286
	b9 = base.I32_wrap_i64(bj + bk*ep)
	eq = base.I64_div_u_s(aw, eo)
	if base.I32_wrap_i64(aw+eq*ep) == 0 {
		b4 = b9
		b5 = b8
		bj = bk
		b6 = aN
		aw = eq
		goto V
	}
	w = b9
	ax = aw
	U = b8
	O = bk
	V = aN
	W = b7
	goto c
W:
	aN = 0
	goto X
z:
	ca = 4
	goto A
B:
	cb = ca
	goto C
D:
	cc = cb
	goto E
G:
	eu = base.I64_div_u_s(g, int64(100))
	cd = base.B2i32(49 < uint64(eu*-100+g))
	bl = eu
	aO = 2
	ev = es
	bm = et
	goto H
}
