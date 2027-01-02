package p268

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p267"
	"math"
	"unsafe"
)

func Fn63(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var z, a, A, B, C, c, D, E, F, G, H, I, h, e, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X int32
	var d, Y, Z, aa, ab, ac, ad, ae, af, ag, i, ah, ai, aj, ak, al int64
	var am, an, ao, f, ap, j, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var k, l, aA, aB, aC, aD, aE, aF, n, o, aG, aH, p, aI, aJ, aK int64
	var aL, aM, q, r, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, s int64
	var g, aY, t, u, v, w, aZ, x, y, a0, a1 float64
	z = m.G0
	a = z - 2624
	m.G0 = a
	if 33030144 <= uint32(a+576) {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(A-(a+576)) < 131073 {
		goto f
	}
	Fn8678(m, a+576)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 37
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	C = *(*int32)(unsafe.Add(b, _consts[0]))
	c = C + l1
	Y = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Y
	aY = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = aY
	Z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aa
	Fn10157(m, a+512, a+400, 214592, 5418816)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ac
	Fn10157(m, a+496, a+384, 368, 5418888)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ag
	Fn9900(m, a+560, a+368, a+352)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(i+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+560))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto g
	}
b:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(l0))) = s
	m.G0 = a + 2624
	return
a:
	return
g:
	aj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ak
	Fn10157(m, a+544, a+320, 214592, 5418960)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	Fn10157(m, a+432, a+304, 111736, 5419032)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	ap = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ap
	v = *(*float64)(unsafe.Add(b, uint32(a)+544))
	w = *(*float64)(unsafe.Add(b, uint32(a)+512))
	j = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if j != 1 {
		goto i
	}
	if f != 1 {
		goto c
	}
	if base.F64_eq(v, w) != 0 {
		goto d
	}
c:
	ay = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = az
	Fn10157(m, a+432, a+160, 268120, 5419248)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	Fn10157(m, a+528, a+144, 433000, 5419320)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aD
	Fn9881(m, a+432, a+128, a+112)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+440))
	if P != 7 {
		goto b
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+432))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aF
	Fn10157(m, a+432, a+96, 428560, 5419392)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	aG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aH
	Fn9881(m, a+416, a+80, a+64)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(p+-1) {
		goto j
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+416))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto e
	}
	goto b
h:
	if i == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	G = Fn10003(m, a+336)
	b = m.M
	if G == 0 {
		goto b
	}
	goto g
d:
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = g
	aP = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aP
	a1 = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = a1
	aQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	Fn10157(m, a+464, a+224, 214592, 5419104)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aT
	Fn10157(m, a+448, a+208, 368, 5419176)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aX
	Fn9905(m, a+432, a+192, a+176)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	h = base.I32_wrap_i64(f)
	e = base.I32_wrap_i64(j)
	if e&-129 != 67 {
		goto k
	}
	if h&-129 == 67 {
		goto l
	}
k:
	if e != h {
		goto c
	}
	if e != 4 {
		goto m
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = at
	J = Fn10146(m, a+288, a+272)
	b = m.M
	if J == 0 {
		goto d
	}
	goto c
m:
	if base.I32_trunc_sat_f64_u(v) == base.I32_trunc_sat_f64_u(w) {
		goto d
	}
	goto c
l:
	au = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ax
	K = Fn10130(m, a+256, a+240)
	b = m.M
	if K == 0 {
		goto c
	}
	goto d
e:
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = g
	aK = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aK
	a0 = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = a0
	aL = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aM
	Fn10157(m, a+432, a+32, 667232, 5419464)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = r
	aN = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aO
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9887(m, a+432, a+16, a)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	if p == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aJ
	S = Fn10003(m, a+48)
	b = m.M
	if S == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, q, S, T, U, V, W, X, Y, Z int32
	var aa, ab, r, s, k, f, ac, ad, ae, af, e, t, ag, g, ah, ai int32
	var u, v, l, h, aj, ak, al, am, d, w, an, i, ao, ap int32
	var c, aq, ar, n, x, as, at, o, au, av, aw, ax, y, ay, az, z int64
	var aA, aB, aC, aD, j, A, B, aE, aF, aG, aH, aI, aJ, aK, C, D int64
	var E, aL, p, aM, aN, aO, aP, aQ, aR, F, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, G, H int64
	var I, J, a6, K, a7, a8, a9 float64
	L = m.G0
	b = L - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	Fn10157(m, b+512, b+320, 182856, 4401744)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	I = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	if n == 0 {
		goto k
	}
	if n != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(I) != 0 {
		goto d
	}
k:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = x
e:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	Fn10157(m, b+416, b+288, 3152, 4401888)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if uint32(q&-5) < 3 {
		goto f
	}
	if q&-129 == 67 {
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Fn10157(m, b+416, b+160, 3152, 4401960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a6
	p = y
l:
	if p == 0 {
		goto m
	}
	if p != 7 {
		goto g
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto g
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4692561695720079360
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	Fn10157(m, b+416, b+144, 149184, 4402176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if Z != 0 {
		goto h
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(a8) != 0 {
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
i:
	m.G0 = b + 2592
	return
a:
	return
b:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	p = aL
	goto l
d:
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	Fn10157(m, b+416, b+304, 503728, 4401816)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	J = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = J
	if o == 0 {
		goto e
	}
	if o != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto b
	}
	goto e
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn10157(m, b+416, b+272, 3152, 4402032)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+424)))
	if z == 6 {
		goto n
	}
	K = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = K
	if z != 6 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	Fn10157(m, b+480, b+256, 3152, 4402104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	Fn9896(m, b+464, b+240)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	A = 4632233691727265792
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	Fn9874(m, b+448, b+224, b+208, b+192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if aG&4294967167 != 67 {
		goto p
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
q:
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4692561145964265472
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4692561420842172416
	Fn10143(m, b+512, 3, b+336)
	a = m.M
	goto b
n:
	K = float64(1)
	goto o
p:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	Fn9072(m, b+416, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn10157(m, b+416, b+128, 368, 4402248)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if F == 0 {
		goto r
	}
	if F != 7 {
		goto j
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto j
	}
r:
	ab = 2
	r = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	k = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(ac) <= uint32(f) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = f + s
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = 72
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(f)>>4)))) = uint8(ae)
	e = f
t:
	t = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ag + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn10109(m, e, 0, b+32)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	Fn10157(m, b+496, b+16, 149184, 4402320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Fn10112(m, e, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	goto i
j:
	ai = 3
	u = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[3]))))
	l = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	if uint32(aj) <= uint32(h) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))) = h + v
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(h)>>4)))) = uint8(al)
	d = h
v:
	w = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	i = an + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn10109(m, d, 0, b+112)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	Fn10157(m, b+496, b+96, 149184, 4402392)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	Fn10112(m, d, 1, b+80)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	Fn10157(m, b+416, b+64, 368, 4402464)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn10112(m, d, 2, b+48)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	goto i
s:
	af = Fn10019(m, s, 72)
	a = m.M
	e = af
	goto t
u:
	am = Fn10019(m, v, 72)
	a = m.M
	d = am
	goto v
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, ag, ah, ai, w, c, d, aj, i, q, ak, x, y, z, al int32
	var am, an, j, r, ao, A, B, C, ap, aq, ar, k, s, as, D, E int32
	var F, at, au, G, e, av, l, t, aw, H, I, J, K, ax, L, f int32
	var ay, n, u, az, N, O, P, Q, aA, R, g, aB, o, v, aC, S int32
	var T, U, V, aD, aE, aF int32
	var W, aG, aH, h, X, aI, aJ, aK, aL, Y, aM, aN, aO, aP, Z, aQ int64
	var aR, aS, aT, aU, aa, aV, aW, aX, aY, aZ, ab, a0, a1, a2, a3, a4 int64
	var ac, a5, a6, a7, a8, a9, ba int64
	var ad, ae, p, bb, bc, bd, be, bf, bg float64
	af = m.G0
	b = af - 2304
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(W+-1) {
		goto n
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 222256)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(h) == 0 {
		goto o
	}
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = p
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 7 {
		goto p
	}
	d = w
q:
	if d == 0 {
		i = w
		goto r
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = aj
r:
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[8])))
	if int32(uint32(q)>>16) != i {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + ak
	y = q & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+q&65528)+8)) = 0
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(al)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = p
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Y
	if d != 0 {
		goto t
	}
	j = 0
u:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[9])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	A = c + ao
	B = r & 65535
	C = B << 3
	*(*int64)(unsafe.Add(a, uint32(A+C+r&65528)+8)) = 0
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))) = uint8(ap)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = p
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Z
	if d != 0 {
		goto w
	}
	k = 0
x:
	if k == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(s)>>16) != k {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	D = c + as
	E = s & 65535
	F = E << 3
	*(*int64)(unsafe.Add(a, uint32(D+F+s&65528)+8)) = 0
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))) = uint8(at)
y:
	G = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto z
	}
	e = G
A:
	if e == 0 {
		l = G
		goto B
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	l = av
B:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aw
	I = t & 65535
	J = 3
	K = I << (uint(J) % 32)
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(H+K+t&65528)+8)) = bc
	*(*uint8)(unsafe.Add(a, uint32(H+I+K&524224))) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < uint32(J) {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	L = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto C
	}
	f = L
D:
	if f == 0 {
		n = L
		goto E
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	n = ay
E:
	if n == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(u)>>16) != n {
		goto k
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	N = c + az
	O = u & 65535
	P = 3
	Q = O << (uint(P) % 32)
	be = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(N+Q+u&65528)+8)) = be
	*(*uint8)(unsafe.Add(a, uint32(N+O+Q&524224))) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < uint32(P) {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	R = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 7 {
		goto F
	}
	g = R
G:
	if g == 0 {
		o = R
		goto H
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	o = aB
H:
	if o == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[13])))
	if int32(uint32(v)>>16) != o {
		goto m
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	S = c + aC
	T = v & 65535
	U = 3
	V = T << (uint(U) % 32)
	bg = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(S+V+v&65528)+8)) = bg
	*(*uint8)(unsafe.Add(a, uint32(S+T+V&524224))) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < uint32(U) {
		goto b
	}
	Fn10056(m, g)
	a = m.M
b:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 2304
	return
n:
	if W == 0 {
		goto e
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	ai = Fn10003(m, b+192)
	a = m.M
	if ai == 0 {
		goto e
	}
	goto d
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = base.I32_trunc_sat_f64_u(p)
	goto q
f:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	Fn9166(m, b+2288, b+176, 222232, b+160, 2953536, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto s
t:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = an
	goto u
g:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn9166(m, b+2288, b+144, 222240, b+128, 2953608, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto v
w:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ar
	goto x
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	Fn9166(m, b+2288, b+112, 45288, b+96, 2953680, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto y
z:
	e = base.I32_trunc_sat_f64_u(bb)
	goto A
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	Fn9166(m, b+2288, b+80, 222232, b+64, 2953752, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto j
C:
	f = base.I32_trunc_sat_f64_u(bd)
	goto D
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn9166(m, b+2288, b+48, 222240, b+32, 2953824, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
F:
	g = base.I32_trunc_sat_f64_u(bf)
	goto G
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn9166(m, b+2288, b+16, 45288, b, 2953896, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var C, a, D, E, F, G, H, I, J, K, L, N, O, P, Q, h int32
	var d, i, j, R, S, T, U, V, W, X, Y, Z int32
	var c, aa, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, e, f, l, n, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var o, p, aA, aB, aC, aD, aE, aF, aG, q, aH, aI, r, aJ, s, aK int64
	var t, aL, aM, aN, aO, aP, aQ, u, v, w, aR, aS, aT, x int64
	var y, z, aU, g, aV, A, B, aW, aX, aY float64
	C = m.G0
	a = C - 2608
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(D-(a+544)) < 131073 {
		goto e
	}
	Fn8678(m, a+544)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ab
	Fn10157(m, a+528, a+384, 428560, 4613136)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = af
	Fn9881(m, a+416, a+368, a+352)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+424))
	if 1 < uint64(k+-1) {
		goto i
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+416))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto c
	}
f:
	ao = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ap
	Fn10157(m, a+2592, a+272, 268120, 4613352)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = e
	f = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	Fn10157(m, a+2592, a+256, 433120, 4613424)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	aq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ar
	Fn10157(m, a+448, a+240, 214592, 4613496)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = at
	Fn10157(m, a+432, a+224, 368, 4613568)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = az
	Fn9870(m, a+480, a+208, a+192, a+176)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto j
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+480))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto b
	}
j:
	p = 37
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = p
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = g
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	d = h + l1
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = base.F64_convert_i32_u(i)
	j = h + i
	aA = int64(*(*uint8)(unsafe.Add(b, uint32(j)+96)))
	aV = *(*float64)(unsafe.Add(b, uint32(j)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aC
	Fn10157(m, a+464, a+160, 183536, 4613640)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aG
	Fn9886(m, a+400, a+144, a+128)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(q+-1) {
		goto k
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+400))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto g
	}
b:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(b, uint32(l0))) = x
	m.G0 = a + 2608
	return
a:
	return
c:
	ai = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aj
	Fn10157(m, a+512, a+320, 317016, 4613208)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = al
	Fn10157(m, a+496, a+304, 97528, 4613280)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = an
	K = Fn10129(m, a+288, 97912, 20)
	b = m.M
	if K == 0 {
		goto b
	}
	goto f
i:
	if k == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ah
	H = Fn10003(m, a+336)
	b = m.M
	if H != 0 {
		goto f
	}
	goto c
g:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = g
	r = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aW = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = r
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aJ
	Fn10157(m, a+2592, a+96, 265936, 4613712)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 0
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = t
	if s != t {
		goto l
	}
	aX = *(*float64)(unsafe.Add(b, uint32(a)+496))
	if base.F64_gt(aX, float64(0)) == 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = g
	w = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	aY = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+512)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = w
	aR = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aT
	Fn9887(m, a+2592, a+16, a)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	if q == 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aI
	T = Fn10003(m, a+112)
	b = m.M
	if T == 0 {
		goto b
	}
	goto g
d:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aQ
	Fn10157(m, a+2592, a+48, 139696, 4613784)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	Y = Fn10129(m, a+32, 431232, 7)
	b = m.M
	if Y == 0 {
		goto b
	}
	goto h
l:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aO
	V = Fn10149(m, a+80, a+64)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 1 {
		goto h
	}
	goto d
	goto d
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var x, a, y, z, d, h, e, A, j, B, C, D, k, E, l, F int32
	var G, n, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var c, o, p, U, V, W, q, X, Y, r, Z, i, aa, ab, ac, ad int64
	var ae, af, ag, ah, f, ai, aj, ak, al, am, an, ao, ap, s, aq, ar int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var g, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, t, u, aY, aZ, v, w float64
	x = m.G0
	a = x - 2656
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(y-(a+608)) < 131073 {
		goto d
	}
	Fn8678(m, a+608)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	h = Fn10114(m, l1, 1)
	b = m.M
	e = d + h
	aW = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = aW
	o = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto j
	}
	Fn10056(m, h)
	b = m.M
j:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	j = d + A
	aX = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aX
	p = int64(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	U = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	W = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = U
	Fn623(m, a+576, a+400, a+384)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if 1 < uint64(q+-1) {
		goto k
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+576))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
b:
	T = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if T == 0 {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aT
	Fn10004(m, l0, a+16, a)
	b = m.M
m:
	m.G0 = a + 2656
	return
a:
	return
e:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	k = d + D
	aY = *(*float64)(unsafe.Add(b, uint32(k)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+560)) = aY
	r = int64(*(*uint8)(unsafe.Add(b, uint32(k)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = r
	Z = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Z
	Fn10157(m, a+544, a+352, 3128, 4232256)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if i == 0 {
		goto f
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+544))
	l = base.I32_trunc_sat_f64_u(aZ)
	if i != 7 {
		goto n
	}
	if l == 0 {
		goto f
	}
n:
	F = *(*int32)(unsafe.Add(b, _consts[14]))
	G = Fn10113(m, F+3819, h)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(G)
	n = base.I32_wrap_i64(i)
	if n == 81 {
		goto o
	}
	if n != 72 {
		goto p
	}
	H = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	if H == 0 {
		goto q
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ab
	Fn10157(m, a+480, a+192, 266656, 4232688)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ah
	Fn9870(m, a+496, a+176, a+160, a+144)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
r:
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = an
g:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aP
	goto b
k:
	if q == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Y
	C = Fn10003(m, a+368)
	b = m.M
	if C == 0 {
		goto b
	}
	goto e
h:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aN
	goto g
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = g
	aI = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	Fn9629(m, a+496, a+240, a+224, a+208)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aB
	Fn10157(m, a+464, a+80, 266656, 6240480)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aH
	Fn9870(m, a+512, a+64, a+48, a+32)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
o:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	Fn8778(m, a+432, a+336)
	b = m.M
	s = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(s+-1) {
		goto s
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+432))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto i
	}
	goto c
q:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f
	ai = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn9195(m, a+496, a+128, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto r
i:
	as = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	Fn10157(m, a+480, a+304, 266656, 4232760)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = az
	Fn9870(m, a+496, a+288, a+272, a+256)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
s:
	if s == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ar
	L = Fn10003(m, a+320)
	b = m.M
	if L == 0 {
		goto c
	}
	goto i
l:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aV
	goto m
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, r, c, e, T, f, k, U, s, t, u, V, W int32
	var X, v, g, Y, h, l, Z, w, x, y, aa, ab, ac, ad, ae, z int32
	var n, af, ag, A, i, ah, j, o, ai, B, C, D, aj, ak int32
	var d, al, am, an, ao, E, F, ap, aq, G, ar, as, at, au, av, aw int64
	var ax, ay, H, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var J, K, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var p, q, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, L, N, a7, a8, O, P, a9, ba float64
	Q = m.G0
	b = Q - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(R-(b+432)) < 131073 {
		goto e
	}
	Fn8678(m, b+432)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al == 7 {
		goto k
	}
	e = r
l:
	if e == 0 {
		f = r
		goto m
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = T
m:
	if f == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[15])))
	if int32(uint32(k)>>16) != f {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + U
	t = k & 65535
	u = t << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	a6 = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a6
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	Fn9900(m, b+416, b+288, b+272)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(G+-1) {
		goto o
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+416))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto c
	}
p:
	v = 0
	a7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto q
	}
	g = v
r:
	if g == 0 {
		h = v
		goto s
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Y
s:
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(l)>>16) != h {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + Z
	x = l & 65535
	y = x << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	a8 = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a8
t:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9878(m, b+368, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	Fn9878(m, b+384, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn10157(m, b+400, b+160, 128016, 3988824)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn10157(m, b+352, b+144, 128016, 3988896)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	P = *(*float64)(unsafe.Add(a, uint32(b)+352))
	K = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if K != 1 {
		goto u
	}
	if J != 1 {
		goto b
	}
	if base.F64_ne(O, P) != 0 {
		goto b
	}
d:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	A = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV == 7 {
		goto v
	}
	i = A
w:
	if i == 0 {
		j = A
		goto x
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ah
x:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	B = c + ai
	C = o & 65535
	D = C << 3
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	ba = *(*float64)(unsafe.Add(a, uint32(B+D+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ba
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	m.G0 = b + 2480
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(a5)
	goto l
f:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn9162(m, b+336, b+304, 450064, 3988680)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
o:
	if G == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	X = Fn10003(m, b+256)
	a = m.M
	if X != 0 {
		goto p
	}
	goto c
q:
	g = base.I32_trunc_sat_f64_u(a7)
	goto r
g:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn9162(m, b+336, b+240, 448304, 3988752)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto t
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
u:
	z = base.I32_wrap_i64(J)
	n = base.I32_wrap_i64(K)
	if n&-129 != 67 {
		goto y
	}
	if z&-129 == 67 {
		goto z
	}
y:
	if n != z {
		goto b
	}
	if n != 4 {
		goto A
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	af = Fn10146(m, b+128, b+112)
	a = m.M
	if af != 0 {
		goto b
	}
	goto d
A:
	if base.I32_trunc_sat_f64_u(O) != base.I32_trunc_sat_f64_u(P) {
		goto b
	}
	goto d
z:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	ag = Fn10130(m, b+96, b+80)
	a = m.M
	if ag != 0 {
		goto d
	}
	goto b
v:
	i = base.I32_trunc_sat_f64_u(a9)
	goto w
h:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	Fn9162(m, b+336, b+64, 445432, 3988968)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, e, i, c, S, T, U, j, k, V int32
	var W, X, l, Y, Z, aa, n, h, ab, ac, ad, ae, o, af, ag, ah int32
	var ai int32
	var d, p, aj, ak, q, r, al, am, an, ao, s, ap, aq, t, u, ar int64
	var as, v, w, at, au, x, y, av, aw, z, A, ax, ay, B, C, az int64
	var aA, D, E, F, aB, f, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, G, H, aQ, aR int64
	var I, J, aS, aT, g, K, aU float64
	L = m.G0
	b = L - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto e
	}
h:
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	Fn10157(m, b+592, b+368, 97528, 2683968)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if e|128 != 195 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = i + base.I32_trunc_sat_f64_u(aS)
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	switch S + -14 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto l
	}
	G = 2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn10004(m, l0, b+48, b+32)
	a = m.M
c:
	m.G0 = b + 2656
	return
d:
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto m
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
g:
	if p == 0 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ak
	P = Fn10003(m, b+384)
	a = m.M
	if P != 0 {
		goto h
	}
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
b:
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(E == 0) == 0 {
		goto n
	}
	g = float64(1)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = g
	K = float64(0)
	if base.F64_gt(g, K)|base.F64_lt(g, K) != 0 {
		goto p
	}
	o = i + l1
	aU = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aU
	F = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	Fn10157(m, b+560, b+160, 6328, 2684040)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto q
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
r:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	D = 4681564380419063808
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	ae = Fn10130(m, b+224, b+208)
	a = m.M
	if ae == 0 {
		goto a
	}
	goto b
j:
	if e != 195 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = Z
t:
	h = n & 65535
	if h == 65 {
		goto u
	}
	if h == 89 {
		goto v
	}
	if h != 82 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	x = 4681567678953947136
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ab = Fn10130(m, b+288, b+272)
	a = m.M
	if ab == 0 {
		goto a
	}
	goto b
k:
	if e != 195 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = W
x:
	if l != 67 {
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	v = 4681566029686505472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	Y = Fn10130(m, b+256, b+240)
	a = m.M
	if Y == 0 {
		goto a
	}
	goto b
i:
	if e != 195 {
		goto y
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = T
z:
	k = j & 65535
	if k == 84 {
		goto r
	}
	if k != 66 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	t = 4681529745802788864
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = Fn10130(m, b+192, b+176)
	a = m.M
	if V == 0 {
		goto a
	}
	goto b
y:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = U
	goto z
w:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = X
	goto x
s:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aa
	goto t
u:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = A
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	B = 4681471471686516736
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	ad = Fn10130(m, b+352, b+336)
	a = m.M
	if ad != 0 {
		goto b
	}
	goto a
v:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	z = 4681731506186485760
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	ac = Fn10130(m, b+320, b+304)
	a = m.M
	if ac == 0 {
		goto a
	}
	goto b
n:
	aT = *(*float64)(unsafe.Add(a, uint32(l5)))
	g = base.F64_convert_i32_u(base.B2i32(E == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aT) == 0))
	goto o
q:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn1351(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var w, a, x, y, z, h, k, e, l, A, B, C, D, E, F, G int32
	var H, f, i, n, I, J, K, L, N, O, P, Q, g, j, o, R int32
	var c, d, p, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, q, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, r, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ int64
	var t, u, v float64
	w = m.G0
	a = w - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(x-(a+672)) < 131073 {
		goto d
	}
	Fn8678(m, a+672)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	z = 0
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	k = h + l1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(k)+224)))
	t = *(*float64)(unsafe.Add(b, uint32(k)+216))
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = base.I64_extend_i32_u(e)
	if e == z {
		goto e
	}
	l = base.I32_trunc_sat_f64_u(t)
	if e != 7 {
		goto h
	}
	if l == 0 {
		goto e
	}
h:
	A = 0
	B = *(*int32)(unsafe.Add(b, _consts[14]))
	C = Fn10113(m, B+5167, A)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = 6
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_u(C)
	Fn9311(m, a+624, a+480, a+464)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 81 {
		goto i
	}
	if e != 72 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(h+l)+12))
	if E == 0 {
		goto k
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	Fn10157(m, a+592, a+240, 221528, 4532712)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ab
	Fn9876(m, a+608, a+224, a+208, a+192, a+176)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
l:
	an = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ao
f:
	m.G0 = a + 2720
	return
a:
	return
g:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aZ
	goto f
b:
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	g = Fn10049(m, Q, 72)
	b = m.M
	j = h + g
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = g + 16
	o = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	aN = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aO
	Fn10109(m, g, o, a+336)
	b = m.M
	aP = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aQ
	Fn10109(m, g, 1, a+320)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(j))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(g)
	s = 72
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = s
	aR = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aX
	Fn8959(m, a+608, a+304, a+288, a+272, a+256)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aE
	Fn10157(m, a+576, a+64, 221528, 6258480)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a))) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aM
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
i:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aq
	Fn8778(m, a+512, a+448)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(r+-1) {
		goto m
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+512))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto c
	}
	goto b
k:
	H = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	f = Fn10049(m, H, 72)
	b = m.M
	i = h + f
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = f + 16
	n = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = n
	ac = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ad
	Fn10109(m, f, n, a+160)
	b = m.M
	ae = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = af
	Fn10109(m, f, 1, a+144)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = base.F64_convert_i32_u(f)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	ag = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = am
	Fn9194(m, a+608, a+128, a+112, a+96, a+80)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
c:
	at = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = au
	Fn10157(m, a+592, a+416, 221528, 4532784)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aC
	Fn9876(m, a+608, a+400, a+384, a+368, a+352)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
m:
	if r == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = as
	J = Fn10003(m, a+432)
	b = m.M
	if J == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, k, c, e, f, O, l, P, Q, R, S, T, U int32
	var V, W, X, d, n, o, Y, p, q, Z, r, s, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al int32
	var g, t, am, an, ao, u, v, ap, aq, ar, as, w, at, h, au, av int64
	var aw, ax, ay, az, aA, aB, x, i, aC, y, z, j, aD, A, aE, aF int64
	var B, aG, C, D, E, F, aH, aI, G, H, I, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, J int64
	var aU, aV, aW, aX, aY float64
	_ = aa
	K = m.G0
	b = K - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	k = 2
	c = Fn10114(m, l1, k)
	a = m.M
	Fn9120(m, b+560, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*float64)(unsafe.Add(a, uint32(b)+560))
	f = e + base.I32_trunc_sat_f64_u(aU)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if l != 0 {
		goto c
	}
	P = Fn10115(m, 451920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(P)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	Fn9394(m, b+576, b+368, 2266224, b+352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	v = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn9304(m, b+576, b+336, b+320, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	if base.I32_wrap_i64(w) == 0 {
		goto e
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	Fn9166(m, b+480, b+288, 6328, b+272, 4029144, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	V = Fn10113(m, U+3428, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(V)
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W == T {
		goto f
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	Fn9166(m, b+576, b+256, 451072, b+240, 4031952, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	d = e + c
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(n)
	o = e + n
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2320)))
	aV = *(*float64)(unsafe.Add(a, uint32(o)+2312))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	Fn9881(m, b+480, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aW
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(p)
	q = e + p
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2336)))
	aX = *(*float64)(unsafe.Add(a, uint32(q)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn9881(m, b+480, b+192, b+176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+480))
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aY
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto h
	}
	Fn10056(m, c)
	a = m.M
h:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aF
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = r + 3426
	aa = Fn10113(m, s, c)
	a = m.M
	ab = Fn10113(m, s, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ab)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	Fn10157(m, b+480, b+160, 376, 4032672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	E = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9136(m, b+480, b+144, b+128, b+112, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn10113(m, r+3427, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ae)
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	H = 4691492970417881088
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	Fn9430(m, b+480, b+96, b+80, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if ag == 0 {
		goto i
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn9166(m, b+480, b+48, 452976, b+32, 4033176, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn9166(m, b+480, b+16, 6328, b, 4033248, 1)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		m.G0 = b + 2640
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(l)
	goto d
i:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, aa, t, g, h, ab, i, n, ac, u, v, w, ad int32
	var ae, af, x, y, ag, ah, z, c, j, ai, k, o, aj, A, B, C int32
	var ak, p, al, am, an, ao, D, f, ap, l, q, aq, E, F, G, H int32
	var ar, as int32
	var d, at, au, av, aw, ax, I, J, K, ay, az, aA, aB, L, N, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, O, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, P, Q, aV, aW, aX, aY, aZ, R, a0, a1, a2, a3, S int64
	var a4, a5, a6, a7, a8, a9, e, T, r, U, V, s, W, ba, bb, bc float64
	var bd, be, bf float64
	X = m.G0
	b = X - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa != 0 {
		goto i
	}
	t = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if at == 7 {
		goto j
	}
	h = t
k:
	if h == 0 {
		i = t
		goto l
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = ab
l:
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[19])))
	if int32(uint32(n)>>16) != i {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	u = g + ac
	v = n & 65535
	w = v << 3
	au = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = au
	a5 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = a5
m:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ax
	*(*float64)(unsafe.Add(a, uint32(l2))) = a6
i:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(I) != 4 {
		goto n
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	K = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	Fn9070(m, b+352, 6, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	s = a7
o:
	W = float64(0)
	if base.F64_gt(s, W)|base.F64_lt(s, W) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag == 0 {
		goto p
	}
	L = 4691486373348114432
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn8916(m, b+2416, b+176, b+160, -1984987660, 3997104)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto q
	}
	j = z
r:
	if j == 0 {
		k = z
		goto s
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ai
s:
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[20])))
	if int32(uint32(o)>>16) != k {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	A = c + aj
	B = o & 65535
	C = B << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aH
	bb = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bb
t:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	p = base.I32_wrap_i64(O)
	if p == 58 {
		goto f
	}
	if p == 195 {
		goto f
	}
	if p != 67 {
		goto u
	}
f:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	Fn9281(m, b+320, b+128, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if an != 58 {
		goto v
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Q = 4691486373348114432
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9241(m, b+304, b+32, b+16, -1984987660, b, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2432
	return
a:
	return
j:
	h = base.I32_trunc_sat_f64_u(a4)
	goto k
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn9162(m, b+2416, b+240, 450824, 3997032)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto m
n:
	if I != 1 {
		goto w
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = a8
x:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
z:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 1
	V = base.F64_convert_i32_u(y & 7)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = V
	s = V
	goto o
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	Fn9067(m, b+2416, b+224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = a9
	goto x
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		x = 0
		goto A
	}
	T = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), T)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto B
	}
	U = r
C:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
A:
	y = x
	goto z
B:
	U = base.F64_add(r, T)
	goto C
p:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	j = base.I32_trunc_sat_f64_u(ba)
	goto r
e:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn9162(m, b+2416, b+144, 450704, 6225792)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
u:
	if O != 1 {
		goto D
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if aQ == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
		bc = *(*float64)(unsafe.Add(a, uint32(b)+352))
		bd = *(*float64)(unsafe.Add(a, uint32(b)+336))
		*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_add(bc, bd)
		goto g
	}
D:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	Fn9558(m, b+320, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
v:
	D = 0
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto E
	}
	f = D
F:
	if f == 0 {
		l = D
		goto G
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	l = ap
G:
	if l == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[21])))
	if int32(uint32(q)>>16) != l {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aq = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aq
	F = q & 65535
	G = 3
	H = F << (uint(G) % 32)
	bf = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(E+H+q&65528)+8)) = bf
	*(*uint8)(unsafe.Add(a, uint32(E+F+H&524224))) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(G) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
	goto b
E:
	f = base.I32_trunc_sat_f64_u(be)
	goto F
h:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	Fn9166(m, b+2416, b+64, 450688, b+48, 3997176, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, O, P, s, t, e, u, Q, R, S, T, U int32
	var f, v, g, w, V, W, c, h, d, X, Y, Z, aa, ab, x, i int32
	var y, ac, ad int32
	var j, ae, af, ag, ah, ai, aj, z, ak, al, am, an, ao, ap, aq, ar int64
	var as, at, A, B, au, av, k, aw, ax, ay, az, aA, aB, aC, aD, C int64
	var D, aE, E, F, aF, aG, G, H, aH, aI, l, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS int64
	var n, I, o, p, aT, q, r float64
	J = m.G0
	b = J - 2496
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+416)) < 131073 {
		goto i
	}
	Fn8678(m, b+416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	Fn10157(m, b+384, b+352, 139696, 6156888)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	O = Fn10129(m, b+336, 48096, 6)
	a = m.M
	if O == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	Fn10157(m, b+368, b+320, 607976, 6156960)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + l1
	n = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = n
	I = *(*float64)(unsafe.Add(a, uint32(b)+368))
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if z != 1 {
		goto j
	}
	if e != 1 {
		goto c
	}
	if base.F64_eq(I, n) != 0 {
		goto f
	}
c:
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10157(m, b+2480, b+240, 139696, 6157032)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	T = Fn10129(m, b+224, 48096, 6)
	a = m.M
	if T == 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn10157(m, b+2480, b+208, 607976, 6157104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	v = f + l1
	p = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = p
	if k != 1 {
		goto k
	}
	if g != 1 {
		goto b
	}
	if base.F64_ne(o, p) != 0 {
		goto b
	}
	c = l2
	h = f
	d = l3
g:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aT = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn10157(m, b+2480, b+128, 139696, 6157176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Y = Fn10129(m, b+112, 595928, 9)
	a = m.M
	if Y == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*float64)(unsafe.Add(a, uint32(l0))) = aT
h:
	m.G0 = b + 2496
	return
a:
	return
f:
	c = l3
	h = s
	d = l2
	goto g
j:
	u = base.I32_wrap_i64(z)
	if u&-129 != 67 {
		goto m
	}
	if e&127 == 67 {
		goto n
	}
m:
	if u != e {
		goto c
	}
	if e != 4 {
		goto o
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	Q = Fn10146(m, b+304, b+288)
	a = m.M
	if Q == 0 {
		goto f
	}
	goto c
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	R = Fn10130(m, b+272, b+256)
	a = m.M
	if R != 0 {
		goto f
	}
	goto c
o:
	if base.I32_trunc_sat_f64_u(I) != base.I32_trunc_sat_f64_u(n) {
		goto c
	}
	goto f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
k:
	w = base.I32_wrap_i64(k)
	if w&-129 != 67 {
		goto p
	}
	if g&127 == 67 {
		goto q
	}
p:
	if w != g {
		goto b
	}
	if g != 4 {
		goto r
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	V = Fn10146(m, b+192, b+176)
	a = m.M
	if V != 0 {
		goto b
	}
	c = l2
	h = f
	d = l3
	goto g
r:
	if base.I32_trunc_sat_f64_u(o) == base.I32_trunc_sat_f64_u(p) {
		c = l2
		h = f
		d = l3
		goto g
	}
	goto b
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	W = Fn10130(m, b+160, b+144)
	a = m.M
	if W != 0 {
		c = l2
		h = f
		d = l3
		goto g
	}
	goto b
l:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	Fn10157(m, b+2480, b+96, 139696, 6157248)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	aa = Fn10129(m, b+80, 48096, 6)
	a = m.M
	if aa == 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn10157(m, b+2480, b+64, 607976, 6157320)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	x = h + l1
	r = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = r
	if l != 1 {
		goto s
	}
	if i != 1 {
		goto d
	}
	if base.F64_eq(q, r) != 0 {
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
e:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto h
s:
	y = base.I32_wrap_i64(l)
	if y&-129 != 67 {
		goto t
	}
	if i&127 == 67 {
		goto u
	}
t:
	if y != i {
		goto d
	}
	if i != 4 {
		goto v
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	ac = Fn10146(m, b+48, b+32)
	a = m.M
	if ac == 0 {
		goto e
	}
	goto d
v:
	if base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(r) {
		goto e
	}
	goto d
u:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aQ
	ad = Fn10130(m, b+16, b)
	a = m.M
	if ad == 0 {
		goto d
	}
	goto e
	goto e
}
func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ai, b, aj, ak, al, am, w, c, d, an, j, q, ao, x, y, z int32
	var ap, aq, A, e, ar, k, r, as, B, C, D, at, au, E, f, av int32
	var l, s, aw, F, G, H, I, ax, J, g, ay, n, t, az, K, L int32
	var N, O, aA, P, h, aB, o, u, aC, Q, R, S, T, aD, U, i int32
	var aE, p, v, aF, V, W, X, Y, aG, aH, aI int32
	var Z, aJ, aK, aa, aL, aM, aN, aO, aP, ab, aQ, aR, aS, aT, aU, aV int64
	var ac, aW, aX, aY, aZ, a0, ad, a1, a2, a3, a4, a5, ae, a6, a7, a8 int64
	var a9, ba, af, bb, bc, bd, be, bf, bg int64
	var ag, ah, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq float64
	ai = m.G0
	b = ai - 2288
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(Z+-1) {
		goto o
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 465144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aa
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == aa {
		goto q
	}
	d = w
r:
	if d == 0 {
		j = w
		goto s
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = an
s:
	if j == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[26])))
	if int32(uint32(q)>>16) != j {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + ao
	y = q & 65535
	z = y << 3
	*(*int64)(unsafe.Add(a, uint32(x+z+q&65528)+8)) = 0
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))) = uint8(ap)
	Fn10056(m, d)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	ab = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ab
	A = 0
	bi = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == ab {
		goto u
	}
	e = A
v:
	if e == 0 {
		k = A
		goto w
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = ar
w:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + as
	C = r & 65535
	D = C << 3
	*(*int64)(unsafe.Add(a, uint32(B+D+r&65528)+8)) = 0
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))) = uint8(at)
	Fn10056(m, e)
	a = m.M
x:
	E = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aV == 7 {
		goto y
	}
	f = E
z:
	if f == 0 {
		l = E
		goto A
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	l = av
A:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[28])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + aw
	G = s & 65535
	H = 3
	I = G << (uint(H) % 32)
	bk = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(F+I+s&65528)+8)) = bk
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < uint32(H) {
		goto i
	}
	Fn10056(m, f)
	a = m.M
i:
	J = 0
	bl = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto B
	}
	g = J
C:
	if g == 0 {
		n = J
		goto D
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	n = ay
D:
	if n == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[29])))
	if int32(uint32(t)>>16) != n {
		goto j
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + az
	L = t & 65535
	N = 3
	O = L << (uint(N) % 32)
	bm = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(K+O+t&65528)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < uint32(N) {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	P = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto E
	}
	h = P
F:
	if h == 0 {
		o = P
		goto G
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	o = aB
G:
	if o == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[30])))
	if int32(uint32(u)>>16) != o {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	Q = c + aC
	R = u & 65535
	S = 3
	T = R << (uint(S) % 32)
	bo = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(Q+T+u&65528)+8)) = bo
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(S) {
		goto m
	}
	Fn10056(m, h)
	a = m.M
m:
	U = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto H
	}
	i = U
I:
	if i == 0 {
		p = U
		goto J
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	p = aE
J:
	if p == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[31])))
	if int32(uint32(v)>>16) != p {
		goto n
	}
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	V = c + aF
	W = v & 65535
	X = 3
	Y = W << (uint(X) % 32)
	bq = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(V+Y+v&65528)+8)) = bq
	*(*uint8)(unsafe.Add(a, uint32(V+W+Y&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(X) {
		goto b
	}
	Fn10056(m, i)
	a = m.M
b:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	m.G0 = b + 2288
	return
o:
	if Z == 0 {
		goto e
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	al = Fn10003(m, b+192)
	a = m.M
	if al == 0 {
		goto e
	}
	goto d
p:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = base.I32_trunc_sat_f64_u(bh)
	goto r
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	Fn9166(m, b+2272, b+176, 441984, b+160, 4181928, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto t
u:
	e = base.I32_trunc_sat_f64_u(bi)
	goto v
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	Fn9166(m, b+2272, b+144, 464968, b+128, 4182000, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto x
y:
	f = base.I32_trunc_sat_f64_u(bj)
	goto z
h:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	Fn9166(m, b+2272, b+112, 428544, b+96, 4182072, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
B:
	g = base.I32_trunc_sat_f64_u(bl)
	goto C
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	Fn9166(m, b+2272, b+80, 268120, b+64, 4182144, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto k
E:
	h = base.I32_trunc_sat_f64_u(bn)
	goto F
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	Fn9166(m, b+2272, b+48, 245536, b+32, 4182216, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
H:
	i = base.I32_trunc_sat_f64_u(bp)
	goto I
n:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9166(m, b+2272, b+16, 455032, b, 4182288, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, K, L, o, N, f, g, O, e int32
	var p, P, Q, R, S, T, U, V, W, i, j, q, X, r, d, s int32
	var Y, Z, aa, ab, ac int32
	var c, t, ad, ae, h, af, ag, ah, ai, aj, ak, al, am, u, an, ao int64
	var ap, aq, ar, as, at, v, au, av, aw, ax, ay, az, aA, aB, w, x int64
	var aC, aD, y, aE, k, aF, aG, aH, l, z, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, A, aX, aY, aZ, a0, a1, a2 int64
	var a3 int64
	var a4, n, a5, a6, B, C, a7, a8, a9, ba, bb, bc, bd float64
	D = m.G0
	b = D - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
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
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == c {
		goto d
	}
	if t != 7 {
		goto i
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(a4) == 0 {
		goto d
	}
i:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	Fn10157(m, b+368, b+312, 428544, 4182792)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	n = *(*float64)(unsafe.Add(a, uint32(b)+368))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = n
	if h == 0 {
		goto j
	}
	if h != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(n) != 0 {
		goto e
	}
j:
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn10157(m, b+480, b+280, 97528, 4182864)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	I = Fn10129(m, b+264, 98256, 7)
	a = m.M
	if I != 0 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	Fn10157(m, b+464, b+248, 97528, 4182936)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	K = Fn10129(m, b+232, 102760, 4)
	a = m.M
	if K == 0 {
		goto l
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	o = L + l1
	a5 = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a5
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	Fn10157(m, b+432, b+216, 6328, 4183008)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	f = b + 352
	g = b + 200
	O = m.G0
	e = O - 48
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p == 6 {
		goto m
	}
	if p != 33 {
		goto n
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ar
	Fn8721(m, e+32, e+16)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = at
	Fn8779(m, f, e)
	a = m.M
f:
	m.G0 = e + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(v+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+352))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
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
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	q = j + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+48)))
	a7 = *(*float64)(unsafe.Add(a, uint32(i)))
	a8 = *(*float64)(unsafe.Add(a, uint32(q)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn10157(m, b+368, b+72, 6328, 4183224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	r = 6
	Fn9120(m, b+384, r)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = j + base.I32_trunc_sat_f64_u(a9)
	ba = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ba
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = n
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aT)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bb
	aU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aU)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bc
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aV)
	bd = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bd
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = a7
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if s != 0 {
		goto p
	}
	Y = Fn10115(m, 465024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(Y)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	Fn9394(m, b+368, b+56, 2278680, b+40)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	Fn9900(m, l0, b+24, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 2560
	return
e:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aG
	Fn10157(m, b+480, b+296, 430896, 4183152)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	l = aH
	i = b + 480
	goto b
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	l = k
	i = b + 464
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(a6))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto f
g:
	Fn9120(m, b+416, 4)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	Fn10157(m, b+400, b+168, 376, 4183080)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn9306(m, b+368, b+152, b+136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = -2251799813685248
	w = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	aC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	Fn9895(m, b+368, b+120, b+104, b+88, 0, b+344)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	l = y
	i = b + 464
	goto b
o:
	if v == 0 {
		goto h
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = av
	S = Fn10003(m, b+184)
	a = m.M
	if S == 0 {
		goto h
	}
	goto g
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	goto q
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, X, Y, r, c, e, Z, f, n, aa, s, t, u int32
	var ab, ac, v, g, ad, h, o, ae, w, x, y, af, ag, z, i, ah int32
	var j, p, ai, A, B, C, aj, ak, D, k, al, l, q, am, E, F int32
	var G, an, ao, ap, aq int32
	var d, H, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var I, J, K, L, aF, aG, aH, aI, aJ, aK, N, O, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, P, Q, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var R, S, a3, a4, a5, a6, a7, a8, T int64
	var a9, ba, bb, bc, bd, be, bf, bg, bh float64
	U = m.G0
	b = U - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if H == d {
		goto c
	}
	if H != 7 {
		goto h
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto c
	}
h:
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	Fn10157(m, b+336, b+256, 111736, 3932736)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn10157(m, b+304, b+240, 127048, 3932808)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aB == 7 {
		goto i
	}
	e = r
j:
	if e == 0 {
		f = r
		goto k
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = Z
k:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + aa
	t = n & 65535
	u = t << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	bb = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bb
l:
	I = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	K = 4683224642977005568
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn9870(m, b+288, b+208, b+192, b+176)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto m
	}
	g = v
n:
	if g == 0 {
		h = v
		goto o
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ad
o:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ae
	x = o & 65535
	y = x << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	bd = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bd
p:
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	Fn9881(m, b+288, b+144, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	z = 0
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto q
	}
	i = z
r:
	if i == 0 {
		j = z
		goto s
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ah
s:
	if j == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(p)>>16) != j {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ai
	B = p & 65535
	C = B << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	bf = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bf
t:
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	Fn9870(m, b+288, b+96, b+80, b+64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	D = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto u
	}
	k = D
v:
	if k == 0 {
		l = D
		goto w
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = al
w:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + am
	F = q & 65535
	G = F << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a0
	bh = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bh
x:
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto y
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
z:
	m.G0 = b + 2416
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_trunc_sat_f64_u(ba)
	goto j
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	Fn9162(m, b+288, b+224, 444072, 3932880)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bc)
	goto n
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	Fn9162(m, b+288, b+160, 444040, 3932952)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(be)
	goto r
f:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn9162(m, b+288, b+112, 443768, 3933024)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto t
u:
	k = base.I32_trunc_sat_f64_u(bg)
	goto v
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn9162(m, b+288, b+48, 443768, 3933096)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
y:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto z
}
func Fn3261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, V, e, d, W, X, o, f, Y, g, j, Z, p, q int32
	var r, aa, ab, ac, s, h, ad, i, k, ae, t, u, v, af, ag, ah int32
	var ai, aj, w, ak, al, am, an int32
	var c, x, ao, y, ap, aq, z, ar, as, at, l, n, A, au, av, aw int64
	var B, ax, ay, C, az, aA, aB, aC, aD, D, aE, aF, aG, aH, aI, aJ int64
	var E, aK, aL, aM, F, G, aN, aO, aP, aQ, H, I, J, K, L, aR int64
	var aS, aT, aU, aV int64
	var aW, N, O, P, aX, aY, Q, R, S, aZ, a0, a1, a2 float64
	T = m.G0
	b = T - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	ao = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	Fn10157(m, b+528, b+320, 127960, 3553872)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(y+-1) {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+528))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
b:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	w = e + aj
	a0 = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a0
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn10157(m, b+448, b+144, 376, 3554160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn8763(m, b+384, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	G = 4688576103508344832
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	aN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn9218(m, b+432, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = a2
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	aV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	m.G0 = b + 2608
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	P = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = P
	o = 0
	if z == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = Y
l:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[38])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	p = e + Z
	q = j & 65535
	r = q << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	aX = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aX
m:
	l = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	aY = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	Fn9870(m, b+400, b+272, b+256, b+240)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(B+-1) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+400))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
o:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	S = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = S
	s = 0
	if C == 7 {
		goto p
	}
	h = s
q:
	if h == 0 {
		i = s
		goto r
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = ad
r:
	if i == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[39])))
	if int32(uint32(k)>>16) != i {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	t = e + ae
	u = k & 65535
	v = u << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	aZ = *(*float64)(unsafe.Add(a, uint32(t+v+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aZ
g:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = Fn10113(m, ag+2333, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ah)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	Fn9870(m, l0, b+192, b+176, b+160)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto i
h:
	if y == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	X = Fn10003(m, b+304)
	a = m.M
	if X == 0 {
		goto b
	}
	goto d
j:
	f = base.I32_trunc_sat_f64_u(P)
	goto k
e:
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn9162(m, b+416, b+288, 308560, 3553944)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	if B == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	ac = Fn10003(m, b+224)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(S)
	goto q
f:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	Fn9162(m, b+416, b+208, 308600, 3554016)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, b, W, X, r, c, g, Y, h, n, Z, s, t, u, aa, v int32
	var i, ab, j, o, ac, w, x, y, ad, ae, af, ag, ah, ai, aj, ak int32
	var z, e, al, k, p, am, A, B, C, D, an, E, f, ao, l, q int32
	var ap, F, G, H, I, aq, ar, as, at int32
	var d, au, av, aw, ax, J, K, ay, az, aA, aB, L, N, aC, aD, O int64
	var aE, aF, aG, aH, P, Q, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, R, S, aU, T, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3 int64
	var a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg float64
	V = m.G0
	b = V - 2368
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(W-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto i
	}
	g = r
j:
	if g == 0 {
		h = r
		goto k
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Y
k:
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[40])))
	if int32(uint32(n)>>16) != h {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + Z
	t = n & 65535
	u = t << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = av
	a9 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = a9
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	v = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay == 7 {
		goto m
	}
	i = v
n:
	if i == 0 {
		j = v
		goto o
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ab
o:
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(o)>>16) != j {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	w = c + ac
	x = o & 65535
	y = x << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = az
	bb = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = bb
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	aC = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
q:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(b)+248)))
	if O != 7 {
		goto r
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.I32_trunc_sat_f64_u(bc) == 0 {
		goto s
	}
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	Fn10157(m, b+272, b+160, 487968, 4364664)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn10157(m, b+208, b+144, 5336, 4364736)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ag == 0 {
		goto t
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn9166(m, b+2352, b+128, 487968, b+112, 4364808, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if O == 0 {
		goto u
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	Fn9166(m, b+2352, b+96, 5336, b+80, 4364880, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	Fn10157(m, b+2352, b+64, 487968, 4364592)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		R = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
		S = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
		goto q
	}
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(a8)
	goto j
d:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9162(m, b+2352, b+192, 487888, 4364448)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
m:
	i = base.I32_trunc_sat_f64_u(ba)
	goto n
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn9162(m, b+2352, b+176, 151160, 4364520)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
v:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto v
	}
	z = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aU == 7 {
		goto w
	}
	e = z
x:
	if e == 0 {
		k = z
		goto y
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = al
y:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[42])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	am = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + am
	B = p & 65535
	C = 3
	D = B << (uint(C) % 32)
	be = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(A+D+p&65528)+8)) = be
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(C) {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	E = 0
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto z
	}
	f = E
A:
	if f == 0 {
		l = E
		goto B
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	l = ao
B:
	if l == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(q)>>16) != l {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	ap = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	F = c + ap
	G = q & 65535
	H = 3
	I = G << (uint(H) % 32)
	bg = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(F+I+q&65528)+8)) = bg
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < uint32(H) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	m.G0 = b + 2368
	return
w:
	e = base.I32_trunc_sat_f64_u(bd)
	goto x
f:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn9166(m, b+2352, b+48, 487888, b+32, 4364952, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
z:
	f = base.I32_trunc_sat_f64_u(bf)
	goto A
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+2352, b+16, 151160, b, 4365024, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, O, c, o, P, Q, p, e, R, f, k, S, q int32
	var r, s, T, U, V, g, W, h, l, X, t, u, v, Y, Z, w int32
	var i, aa, j, n, ab, x, y, z, ac, ad, ae int32
	var d, A, af, ag, B, ah, ai, aj, ak, al, am, an, ao, C, D, ap int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, E, F, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, G, H, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, I, J, a4, a5, a6, a7, a8, a9 float64
	K = m.G0
	b = K - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+512)) < 131073 {
		goto b
	}
	Fn8678(m, b+512)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	o = c + l1
	a3 = *(*float64)(unsafe.Add(a, uint32(o)+120))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
	if A != 6 {
		goto h
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn8778(m, b+384, b+240)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(B+-1) {
		goto i
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+384))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto c
	}
d:
	w = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aL == 7 {
		goto j
	}
	i = w
k:
	if i == 0 {
		j = w
		goto l
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aa
l:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[44])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + ab
	y = n & 65535
	z = y << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	a9 = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a9
m:
	G = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn9876(m, b+464, b+80, b+64, b+48, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aW
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto p
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn10004(m, l0, b+16, b)
	a = m.M
q:
	m.G0 = b + 2560
	return
a:
	return
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	Fn10157(m, b+416, b+352, 96720, 6230112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if az == 7 {
		goto r
	}
	g = 0
s:
	if g == 0 {
		h = O
		goto t
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = W
t:
	if h == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[45])))
	if int32(uint32(l)>>16) != h {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + X
	u = l & 65535
	v = u << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	a7 = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a7
u:
	E = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn9933(m, b+480, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
c:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	Fn10157(m, b+448, b+208, 96720, 4071264)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if al == 7 {
		goto v
	}
	e = p
w:
	if e == 0 {
		f = p
		goto x
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = R
x:
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(k)>>16) != f {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + S
	r = k & 65535
	s = r << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	a5 = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a5
y:
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn9933(m, b+464, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
i:
	if B == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	P = Fn10003(m, b+224)
	a = m.M
	if P == 0 {
		goto d
	}
	goto c
v:
	e = base.I32_trunc_sat_f64_u(a4)
	goto w
g:
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn9162(m, b+400, b+192, 130592, 4071336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto y
r:
	g = base.I32_trunc_sat_f64_u(a6)
	goto s
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn9162(m, b+368, b+336, 130592, 6230184)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
j:
	i = base.I32_trunc_sat_f64_u(a8)
	goto k
e:
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	Fn9162(m, b+400, b+96, 130592, 4071408)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
	goto q
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, X, Y, Z, aa, o, ab, ac, ad, p, q, ae, af int32
	var e, d, ag, ah, r, s, i, f, ai, aj, ak, al, c, t, am, g int32
	var an, ao, ap int32
	var h, u, aq, ar, v, w, as, at, x, y, au, av, z, aw, ax, A int64
	var B, ay, az, j, aA, C, D, aB, aC, aD, aE, aF, aG, aH, aI, E int64
	var aJ, aK, F, G, aL, aM, H, I, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var J, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, K, k, a4, a5, L, l, N, O, P, n, Q, R, S, a6 float64
	var a7, T float64
	U = m.G0
	b = U - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	Fn9878(m, b+528, b+336, b+320)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = w
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	Fn9878(m, b+512, b+304, b+288)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if base.I32_wrap_i64(x) != 4 {
		goto c
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	z = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	Fn9070(m, b+496, 3, b+256, b+240)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = a2
d:
	A = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	Fn9878(m, b+432, b+224, b+208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	if base.I32_wrap_i64(j) != 4 {
		goto e
	}
	C = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9070(m, b+432, 3, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	l = a4
f:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = l
	q = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = Fn10049(m, af, 72)
	a = m.M
	d = ae + e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn10109(m, e, q, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4576918229304087675
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(e)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	Fn8761(m, b+432, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+432))
	O = float64(2)
	P = base.F64_sub(O, k)
	n = base.F64_mul(P, N)
	if base.F64_le(n, float64(1)) != 0 {
		goto g
	}
	Q = base.F64_sub(O, n)
h:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_div(base.F64_mul(k, N), Q)
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = F
	R = *(*float64)(unsafe.Add(a, uint32(b)+512))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 0
i:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ah = 3
	r = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	i = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(ai) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + s
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = 72
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(f)>>4)))) = uint8(ak)
	c = f
k:
	t = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	g = am + c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn10109(m, c, 0, b+112)
	a = m.M
	if base.I32_wrap_i64(G) != 4 {
		goto l
	}
	H = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn9070(m, b+432, 2, b+80, b+64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	Fn10112(m, c, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_mul(base.F64_mul(base.F64_mul(P, l), float64(0.5)), float64(100))
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	aV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	Fn10112(m, c, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(c)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2592
	return
a:
	return
c:
	if x == 1 {
		o = b + 512
		goto p
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	Fn9067(m, b+432, b+272)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = b + 432
p:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	a3 = *(*float64)(unsafe.Add(a, uint32(o)))
	K = base.F64_div(a3, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = K
	k = K
	goto d
e:
	if j == 1 {
		p = b + 512
		goto q
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	Fn9067(m, b+432, b+192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = b + 432
q:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	a5 = *(*float64)(unsafe.Add(a, uint32(p)))
	L = base.F64_div(a5, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = L
	l = L
	goto f
g:
	Q = n
	goto h
j:
	al = Fn10019(m, s, 72)
	a = m.M
	c = al
	goto k
l:
	if G == 1 {
		T = a6
		goto r
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	Fn9067(m, b+432, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	T = a7
r:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_mul(T, float64(100))
	goto m
n:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	goto o
}
func Fn4723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, b, O, P, Q, t, l, c, R, u, S, T, d, U, V, W int32
	var X, Y, Z int32
	var e, v, i, aa, ab, ac, w, ad, ae, af, ag, ah, x, ai, n, o int64
	var aj, p, ak, j, y, z, A, al, q, B, C, D, E, am, r, F int64
	var G, H, an, s, ao, ap, aq, ar, as, at, au, av, aw, I, J, k int64
	var K, L, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var f, aJ, aK, aL, aM, g, h, aN float64
	N = m.G0
	b = N - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(v) != 0 {
		i = v
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	i = 7
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Q != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
j:
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ab
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = 3
	Fn9120(m, b+416, t)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = l + base.I32_trunc_sat_f64_u(aJ)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(i)
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681731506186485760
	aK = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aK
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	if u != 0 {
		goto k
	}
	S = Fn10115(m, 196376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(S)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn9394(m, b+368, b+248, 2182560, b+232)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	d = l + l1
	aL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn10157(m, b+368, b+216, 101792, 2834664)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	Fn10157(m, b+368, b+200, 141216, 2834736)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	g = *(*float64)(unsafe.Add(a, uint32(b)+416))
	y = p + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto n
	}
	A = z
o:
	q = A
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	h = *(*float64)(unsafe.Add(a, uint32(b)+448))
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	C = B + -1
	if 3 < uint64(C) {
		goto c
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto p
	}
	D = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(D) {
		goto q
	}
	E = D
r:
	r = E
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	F = i + -1
	if 3 < uint64(F) {
		goto d
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto s
	}
	G = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(G) {
		goto t
	}
	H = G
u:
	s = H
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	Fn9895(m, b+368, b+184, b+168, b+152, 5, b+296)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	aN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aN
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	Fn10157(m, b+368, b+136, 151856, 2834808)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = J
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = 4684457745267556352
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	ax = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn9924(m, b+368, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto v
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
w:
	m.G0 = b + 2512
	return
a:
	return
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto l
b:
	q = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto f
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	al = Fn9997(m, g)
	a = m.M
	q = al
	goto f
n:
	A = 9221120237041090560
	goto o
c:
	r = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
p:
	if base.F64_ge(h, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
y:
	am = Fn9997(m, h)
	a = m.M
	r = am
	goto g
q:
	E = 9221120237041090560
	goto r
d:
	s = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
s:
	if base.F64_ge(f, float64(0)) == 0 {
		goto z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
z:
	an = Fn9997(m, f)
	a = m.M
	s = an
	goto h
t:
	H = 9221120237041090560
	goto u
v:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto w
}
func Fn5048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, J, K, q, c, f, L, g, o, N, r, s, t int32
	var O, P, Q, R, S, h, i, u, T, U, V, v, d, j, W, k int32
	var p, X, w, x, y, Y, Z, aa, ab, ac, l, n, z, A, ad, ae int32
	var af int32
	var e, ag, ah, ai, aj, ak, al, am, an, B, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, C, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, aN, D, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, E, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F int64
	var ba, bb, bc, bd, be, bf float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ah
	Fn10157(m, b+512, b+400, 715680, 5479296)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	K = Fn10129(m, b+384, 715584, 3)
	a = m.M
	if K == 0 {
		goto f
	}
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto g
	}
	f = q
h:
	if f == 0 {
		g = q
		goto i
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = L
i:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[48])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + N
	s = o & 65535
	t = s << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	bb = *(*float64)(unsafe.Add(a, uint32(r+t+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bb
j:
	B = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	if base.I32_wrap_i64(B) != 72 {
		goto k
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+496))
	P = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bc))+12))
	if P == 0 {
		goto l
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn10157(m, b+480, b+288, 111680, 5479440)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	Fn9870(m, b+448, b+272, b+256, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2576
	return
a:
	return
f:
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto m
	}
	j = v
n:
	if j == 0 {
		k = v
		goto o
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = W
o:
	if k == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[49])))
	if int32(uint32(p)>>16) != k {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	w = d + X
	x = p & 65535
	y = x << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aL
	be = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = be
p:
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	if base.I32_wrap_i64(D) != 72 {
		goto q
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+496))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bf))+12))
	if Z == 0 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn10157(m, b+480, b+96, 111680, 5479584)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn9870(m, b+448, b+80, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	f = base.I32_trunc_sat_f64_u(ba)
	goto h
d:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	Fn9162(m, b+448, b+368, 720848, 5479368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	Fn10157(m, b+464, b+352, 111680, 6290952)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aJ
	Fn9870(m, b+448, b+336, b+320, b+304)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	h = Fn10049(m, S, 72)
	a = m.M
	i = c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	Fn10109(m, h, u, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(h)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn9301(m, b+448, b+208, b+192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	j = base.I32_trunc_sat_f64_u(bd)
	goto n
e:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn9162(m, b+448, b+176, 243488, 5479512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
q:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	Fn10157(m, b+464, b+160, 111680, 6291024)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	Fn9870(m, b+448, b+144, b+128, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	l = Fn10049(m, ac, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	z = 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn10109(m, l, A, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(l)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	Fn9301(m, b+448, b+z, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var w, a, x, y, z, e, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q int32
	var c, k, R, f, S, T, U, V, l, W, X, Y, Z, aa, n, ab int64
	var g, ac, ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD, p int64
	var q, h, r, aE, aF, aG, i, aH, aI, aJ, aK, aL, aM int64
	var aN, s, t, aO, aP, u, v, aQ, j float64
	_ = N
	w = m.G0
	a = w - 2784
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(x-(a+736)) < 131073 {
		goto c
	}
	Fn8678(m, a+736)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	e = z + l2
	k = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	aN = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = k
	R = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = R
	Fn10157(m, a+704, a+336, 104176, 2900616)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	S = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = V
	Fn9870(m, a+528, a+320, a+304, a+288)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(l+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+528))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
e:
	aP = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = aP
	n = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	ab = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ab
	Fn10157(m, a+656, a+240, 110800, 2900760)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	ac = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = af
	Fn9870(m, a+496, a+224, a+208, a+192)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(o+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+496))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
i:
	i = 195
	j = float64(111704)
f:
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = j
	Q = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if Q == 0 {
		goto j
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aK
	Fn10004(m, l0, a+16, a)
	b = m.M
k:
	m.G0 = a + 2784
	return
a:
	return
d:
	Y = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = Z
	Fn10157(m, a+576, a+256, 368, 2900688)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+584))
	aO = *(*float64)(unsafe.Add(b, uint32(a)+576))
	i = aa
	j = aO
	goto f
g:
	if l == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = X
	C = Fn10003(m, a+272)
	b = m.M
	if C == 0 {
		goto e
	}
	goto d
b:
	ai = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aj
	Fn10157(m, a+640, a+160, 131176, 2900832)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = al
	Fn10157(m, a+624, a+144, 368, 2900904)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if am&4294967167 != 67 {
		goto l
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ao
m:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = au
	Fn10157(m, a+592, a+112, 127160, 2900976)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, _consts[14]))
	N = Fn10113(m, L+1082, l2)
	b = m.M
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	av = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ay
	Fn5071(m, a+560, a+96, l2, a+80, a+64, a+48)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if az&4294967167 != 67 {
		goto n
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aB
o:
	p = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = q
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = h
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = r
	aE = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	Fn10143(m, a+432, 5, a+352)
	b = m.M
	aG = *(*int64)(unsafe.Add(b, uint32(a)+440))
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+432))
	i = aG
	j = aQ
	goto f
h:
	if o == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ah
	G = Fn10003(m, a+176)
	b = m.M
	if G != 0 {
		goto i
	}
	goto b
l:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aq
	Fn9072(m, a+576, a+128)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
n:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aD
	Fn9072(m, a+432, a+32)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
j:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aM
	goto k
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, p, c, e, X, f, l, Y, q, r, s, Z, aa int32
	var ab, t, g, ac, h, n, ad, u, v, w, ae, af, ag, x, i, ah int32
	var j, o, ai, y, z, A, aj, ak, al, am, an, ao, ap, aq int32
	var k, ar, as, at, au, B, C, av, aw, D, ax, ay, az, aA, aB, aC int64
	var E, F, aD, aE, G, aF, aG, aH, aI, aJ, aK, H, I, aL, aM, J int64
	var aN, aO, d, aP, aQ, aR, aS, K, aT, aU, L, N, aV, aW, aX, aY int64
	var aZ, a0 int64
	var a1, a2, O, P, a3, a4, Q, R, a5, a6, S, T float64
	U = m.G0
	b = U - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+528)) < 131073 {
		goto f
	}
	Fn8678(m, b+528)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = k
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ar == 7 {
		goto j
	}
	e = p
k:
	if e == 0 {
		f = p
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = X
l:
	if f == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[50])))
	if int32(uint32(l)>>16) != f {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	q = c + Y
	r = l & 65535
	s = r << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	a2 = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a2
m:
	B = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = B
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn9881(m, b+448, b+304, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(D+-1) {
		goto n
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+448))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) != 1 {
		goto c
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn6844(m, b+464, l1, b+128, b+112, b+96, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto o
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
p:
	m.G0 = b + 2576
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a1)
	goto k
g:
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	Fn9162(m, b+464, b+320, 97816, 4132320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
d:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn10155(m, b+480, b+64, 454800, 4132536, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	N = 4691663669598093312
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	aV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	Fn9870(m, b+400, b+48, b+32, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	Fn10015(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if az == 7 {
		goto q
	}
	g = t
r:
	if g == 0 {
		h = t
		goto s
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ac
s:
	if h == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[51])))
	if int32(uint32(n)>>16) != h {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + ad
	v = n & 65535
	w = v << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	a4 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a4
t:
	E = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	Fn9881(m, b+432, b+240, b+224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(G+-1) {
		goto u
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+432))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto e
	}
	goto b
n:
	if D == 0 {
		goto c
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	ab = Fn10003(m, b+272)
	a = m.M
	if ab != 0 {
		goto b
	}
	goto c
q:
	g = base.I32_trunc_sat_f64_u(a3)
	goto r
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	Fn9162(m, b+464, b+256, 103960, 4132392)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto t
e:
	x = 0
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aH == 7 {
		goto v
	}
	i = x
w:
	if i == 0 {
		j = x
		goto x
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ah
x:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[52])))
	if int32(uint32(o)>>16) != j {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ai
	z = o & 65535
	A = z << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aI
	a6 = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a6
y:
	H = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn9881(m, b+416, b+176, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(J+-1) {
		goto z
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+416))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto b
	}
	goto d
u:
	if G == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	ag = Fn10003(m, b+208)
	a = m.M
	if ag != 0 {
		goto b
	}
	goto e
v:
	i = base.I32_trunc_sat_f64_u(a5)
	goto w
i:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn9162(m, b+464, b+192, 103928, 4132464)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto y
z:
	if J == 0 {
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	al = Fn10003(m, b+144)
	a = m.M
	if al == 0 {
		goto d
	}
	goto b
o:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto p
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694484810276536320
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 726168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2483232, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 726192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2483304, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5496576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn7295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, P, t, k, c, Q, u, R, S, d, T, U, V int32
	var W, X, Y int32
	var e, Z, aa, l, ab, v, ac, ad, ae, af, ag, w, ah, n, o, ai int64
	var p, aj, i, x, y, z, ak, q, A, B, C, D, al, r, E, F int64
	var G, am, s, an, ao, ap, aq, ar, as, at, au, av, H, I, j, J int64
	var K, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var f, aI, aJ, aK, aL, g, h, aM float64
	L = m.G0
	b = L - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if P != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4685194143180259328
i:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = 3
	Fn9120(m, b+416, t)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = k + base.I32_trunc_sat_f64_u(aI)
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(l)
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682301602965487616
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	if u != 0 {
		goto j
	}
	R = Fn10115(m, 194336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	ac = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn9394(m, b+368, b+248, 2180328, b+232)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	d = k + l1
	aK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aK
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	ah = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn10157(m, b+368, b+216, 110088, 2826456)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	aL = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	Fn10157(m, b+368, b+200, 127912, 2826528)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aj
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	g = *(*float64)(unsafe.Add(a, uint32(b)+416))
	x = p + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(y) {
		goto m
	}
	z = y
n:
	q = z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	h = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	B = A + -1
	if 3 < uint64(B) {
		goto c
	}
	switch base.I32_wrap_i64(B) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	C = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(C) {
		goto p
	}
	D = C
q:
	r = D
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	E = l + -1
	if 3 < uint64(E) {
		goto d
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto r
	}
	F = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(F) {
		goto s
	}
	G = F
t:
	s = G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9895(m, b+368, b+184, b+168, b+152, 5, b+296)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	aM = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aM
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn10157(m, b+368, b+136, 131160, 2826600)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	K = 4683746636122292224
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	aA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	Fn9924(m, b+368, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10004(m, l0, b+24, b+8)
	a = m.M
v:
	m.G0 = b + 2512
	return
a:
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(u)
	goto k
b:
	q = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto f
l:
	if base.F64_ge(g, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	ak = Fn9997(m, g)
	a = m.M
	q = ak
	goto f
m:
	z = 9221120237041090560
	goto n
c:
	r = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
x:
	al = Fn9997(m, h)
	a = m.M
	r = al
	goto g
p:
	D = 9221120237041090560
	goto q
d:
	s = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto h
r:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
y:
	am = Fn9997(m, f)
	a = m.M
	s = am
	goto h
s:
	G = 9221120237041090560
	goto t
u:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto v
}
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694476976256188416
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 725256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2481576, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 725280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2481648, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5493336)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn7427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a1
	Fn9120(m, b+624, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694474021318688768
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 724912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2480928, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+592, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+576, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+560, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 724952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2481000, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+544, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+528, b+120, 376, 5492976)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+688, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, f, e, i, I, J, q, K, L, N, O, j, P int32
	var r, Q, R, S, g, k, T, d, s, U, V, W, X, Y, Z, aa int32
	var ab, ac int32
	var c, ad, ae, af, t, ag, ah, ai, l, u, aj, ak, al, n, am, an int64
	var ao, ap, aq, ar, as, v, at, au, av, o, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, aE, aF, aG, aH, x, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var y, z, A, aQ, p, B, C, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, h, a6, D, E float64
	F = m.G0
	b = F - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+704)) < 131073 {
		goto c
	}
	Fn8678(m, b+704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = f + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	a1 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a1
	Fn9120(m, b+640, 2)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = f + base.I32_trunc_sat_f64_u(a2)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694475739305607168
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	if q != 0 {
		goto h
	}
	K = Fn10115(m, 725112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn9394(m, b+496, b+392, 2481288, b+376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	a3 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9876(m, b+592, b+312, b+296, b+280, b+264)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+576, 2)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a4
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if r != 0 {
		goto j
	}
	Q = Fn10115(m, 725152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Q)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9394(m, b+496, b+248, 2481360, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o
	aw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	Fn9876(m, b+496, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	w = *(*int64)(unsafe.Add(a, uint32(b)+504))
	h = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = b + 416
	k = b + 152
	T = m.G0
	d = T - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s == 6 {
		goto l
	}
	if s != 33 {
		goto m
	}
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	Fn8721(m, d+32, d+16)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(x+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(r)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*float64)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(a6))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[33]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto d
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+560, 4)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	Fn10157(m, b+544, b+120, 376, 5493192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9306(m, b+496, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = w + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(z) {
		goto p
	}
	A = z
q:
	p = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	B = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+528, b+72, b+56, b+40, 1, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2752
	return
n:
	if x == 0 {
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
b:
	p = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aQ = Fn9997(m, h)
	a = m.M
	p = aQ
	goto g
p:
	A = 9221120237041090560
	goto q
r:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto s
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, Q, c, k, R, S, T, U, e, V, f, l, W int32
	var p, q, r, X, Y, Z, s, g, aa, h, n, ab, t, u, v, ac int32
	var ad, w, ae, x, i, af, j, o, ag, y, z, A, ah, ai, aj, ak int32
	var d, B, al, am, an, C, D, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, E, F, G, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, H, aO, aP, aQ, aR, aS, I, J, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, K, L, a8, a9, ba, bb, bc float64
	N = m.G0
	b = N - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+544)) < 131073 {
		goto c
	}
	Fn8678(m, b+544)
	a = m.M
	P = m.ExcPending
	if P != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	Q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	k = c + l1
	B = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	a5 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	al = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	Fn10157(m, b+496, b+336, 376, 3230232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = an
	Fn8763(m, b+384, b+320)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	D = 4688576515825205248
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	Fn9218(m, b+480, b+304, b+288, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn9876(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto i
	}
	e = 0
j:
	if e == 0 {
		f = Q
		goto k
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = V
k:
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[72])))
	if int32(uint32(l)>>16) != f {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + W
	q = l & 65535
	r = q << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aB
	a7 = *(*float64)(unsafe.Add(a, uint32(p+r+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a7
l:
	E = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	Fn10157(m, b+512, b+176, 263440, 3230376)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(G+-1) {
		goto m
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+512))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto e
	}
b:
	m.G0 = b + 2592
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(a6)
	goto j
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn9162(m, b+352, b+192, 245536, 3230304)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
e:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	s = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aI == 7 {
		goto n
	}
	g = s
o:
	if g == 0 {
		h = s
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
p:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[73])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + ab
	u = n & 65535
	v = u << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aJ
	a9 = *(*float64)(unsafe.Add(a, uint32(t+v+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a9
q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	w = c + ad
	ba = *(*float64)(unsafe.Add(a, uint32(w)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ba
	H = int64(*(*uint8)(unsafe.Add(a, uint32(w)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn10157(m, b+448, b+128, 276344, 3230520)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto r
	}
	i = x
s:
	if i == 0 {
		j = x
		goto t
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = af
t:
	if j == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[74])))
	if int32(uint32(o)>>16) != j {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + ag
	z = o & 65535
	A = z << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	bc = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bc
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn10157(m, b+416, b+96, 263688, 3230664)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	Fn9881(m, b+400, b+80, b+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	Fn9876(m, b+352, b+48, b+32, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
m:
	if G == 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	Z = Fn10003(m, b+160)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto e
n:
	g = base.I32_trunc_sat_f64_u(a8)
	goto o
f:
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	Fn9162(m, b+352, b+144, 245448, 3230448)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto q
r:
	i = base.I32_trunc_sat_f64_u(bb)
	goto s
g:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn9162(m, b+352, b+112, 245536, 3230592)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, p, N, q, O, P, Q, R, r int32
	var k, S, T, U, V, s, l, W, X, c, t, d, e, Y, f, n int32
	var Z, u, v, w, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, x, y, aj, ak, al, am, an, ao, ap, aq int64
	var ar, g, as, at, au, h, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var o, aF, aG, aH, z, A, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, B, C, aY, aZ, a0, a1 int64
	var a2, a3, a4, i, a5, a6, j, a7, D, E, a8, a9 float64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	Fn10157(m, b+384, b+336, 128040, 3988248)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	Fn10157(m, b+352, b+320, 128016, 3988320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if base.I32_wrap_i64(x) == 4 {
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if y&4294967295 != 4 {
		goto k
	}
j:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn9070(m, b+2464, 1, b+272, b+256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	g = an
	i = a2
l:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O != 72 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(a5))))
	h = 1
	j = base.F64_convert_i32_u(Q)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = g
	if g != 1 {
		goto o
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(i, j) != 0 {
		goto b
	}
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	Fn10157(m, b+2464, b+160, 3152, 3988392)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	if o == 0 {
		goto f
	}
	if o != 7 {
		goto p
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(a7) == 0 {
		goto f
	}
p:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn10157(m, b+368, b+144, 3152, 3988464)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	E = *(*float64)(unsafe.Add(a, uint32(b)+368))
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if A != 1 {
		goto q
	}
	c = base.B2i32(z == 1) & base.F64_eq(E, D)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
g:
	m.G0 = b + 2480
	return
a:
	return
k:
	if x == 1 {
		p = b + 368
		goto r
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	Fn9067(m, b+2464, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = b + 2464
r:
	a3 = *(*float64)(unsafe.Add(a, uint32(p)))
	if y == 1 {
		q = b + 352
		goto s
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	Fn9067(m, b+2448, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = b + 2448
s:
	a4 = *(*float64)(unsafe.Add(a, uint32(q)))
	g = 1
	i = base.F64_sub(a3, a4)
	goto l
m:
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn9872(m, b+2464, b+240)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	h = au
	j = a6
	goto n
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
o:
	r = base.I32_wrap_i64(h)
	k = base.I32_wrap_i64(g)
	if k&-129 != 67 {
		goto t
	}
	if r&-129 == 67 {
		goto u
	}
t:
	if k != r {
		goto b
	}
	if k != 4 {
		goto v
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	S = Fn10146(m, b+224, b+208)
	a = m.M
	if S != 0 {
		goto b
	}
	goto d
v:
	if base.I32_trunc_sat_f64_u(i) != base.I32_trunc_sat_f64_u(j) {
		goto b
	}
	goto d
u:
	az = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	T = Fn10130(m, b+192, b+176)
	a = m.M
	if T != 0 {
		goto d
	}
	goto b
f:
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 7 {
		goto w
	}
	e = t
x:
	if e == 0 {
		f = t
		goto y
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = Y
y:
	if f == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[75])))
	if int32(uint32(n)>>16) != f {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	u = d + Z
	v = n & 65535
	w = v << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aR
	a9 = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = a9
i:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	Fn10157(m, b+2464, b+48, 128016, 3988608)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	Fn9909(m, l0, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
q:
	s = base.I32_wrap_i64(z)
	l = base.I32_wrap_i64(A)
	if l&-129 != 67 {
		goto z
	}
	if s&-129 == 67 {
		aI = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
		W = Fn10130(m, b+96, b+80)
		a = m.M
		c = W
		goto c
	}
z:
	if l != s {
		c = 0
		goto c
	}
	if l == 4 {
		aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
		X = Fn10146(m, b+128, b+112)
		a = m.M
		c = base.B2i32(X == 0)
		goto c
	}
	c = base.B2i32(base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(D))
	goto c
w:
	e = base.I32_trunc_sat_f64_u(a8)
	goto x
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	Fn9162(m, b+2464, b+64, 251168, 3988536)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, b, ab, ac, r, c, e, ad, f, n, ae, s, t, u, af, ag int32
	var ah, v, g, ai, h, o, aj, w, x, y, ak, al, am, z, i, an int32
	var j, p, ao, A, B, C, ap, aq, ar, D, k, as, l, q, at, E int32
	var F, G, au, av int32
	var d, aw, ax, ay, az, H, I, J, aA, aB, aC, aD, aE, aF, K, L int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, N, O, P, Q int64
	var R, S, aS, aT, aU, aV, aW, aX, aY, aZ, T, U, V, W, a0, a1 int64
	var X int64
	var a2, a3, Y, Z, a4, a5, a6, a7, a8, a9 float64
	aa = m.G0
	b = aa - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ab-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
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
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto j
	}
	e = r
k:
	if e == 0 {
		f = r
		goto l
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ad
l:
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[76])))
	if int32(uint32(n)>>16) != f {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + ae
	t = n & 65535
	u = t << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	a3 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
m:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	Fn10157(m, b+384, b+256, 444368, 3998904)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(J+-1) {
		goto n
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+384))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto e
	}
b:
	z = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aK == 7 {
		goto o
	}
	i = z
p:
	if i == 0 {
		j = z
		goto q
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = an
q:
	if j == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[77])))
	if int32(uint32(p)>>16) != j {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ao
	B = p & 65535
	C = B << 3
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	a7 = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a7
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	Fn10157(m, b+336, b+144, 128032, 3999192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	P = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	aS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	Fn9933(m, b+336, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto s
	}
	k = D
t:
	if k == 0 {
		l = D
		goto u
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = as
u:
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[78])))
	if int32(uint32(q)>>16) != l {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	E = c + at
	F = q & 65535
	G = F << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	a9 = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a9
h:
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	V = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	Fn9870(m, b+336, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		X = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
		m.G0 = b + 2464
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a2)
	goto k
d:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	Fn9162(m, b+336, b+272, 444352, 3998832)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto m
e:
	v = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto v
	}
	g = v
w:
	if g == 0 {
		h = v
		goto x
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ai
x:
	if h == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[79])))
	if int32(uint32(o)>>16) != h {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + aj
	x = o & 65535
	y = x << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	a5 = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a5
y:
	K = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	Fn10157(m, b+352, b+208, 442000, 3999048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	Fn9881(m, b+336, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
n:
	if J == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	ah = Fn10003(m, b+240)
	a = m.M
	if ah == 0 {
		goto b
	}
	goto e
v:
	g = base.I32_trunc_sat_f64_u(a4)
	goto w
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	Fn9162(m, b+336, b+224, 441472, 3998976)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto y
o:
	i = base.I32_trunc_sat_f64_u(a6)
	goto p
f:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	Fn9162(m, b+336, b+160, 442120, 3999120)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
s:
	k = base.I32_trunc_sat_f64_u(a8)
	goto t
g:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	Fn9162(m, b+336, b+48, 444056, 3999264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ac, b, ad, ae, af, v, c, d, ag, i, p, ah, w, x, y, ai int32
	var aj, ak, j, q, al, z, A, B, am, an, ao, k, r, ap, C, D int32
	var E, aq, ar, as, l, s, at, F, G, H, au, av, I, f, aw, n int32
	var t, ax, J, K, L, N, ay, O, g, az, o, u, aA, P, Q, R int32
	var S, aB, aC, aD int32
	var T, aE, aF, e, U, aG, aH, aI, aJ, V, aK, aL, aM, aN, W, aO int64
	var aP, aQ, aR, X, aS, aT, aU, aV, aW, Y, aX, aY, aZ, a0, a1, Z int64
	var a2, a3, a4, a5, a6, a7 int64
	var aa, ab, h, a8, a9, ba, bb float64
	ac = m.G0
	b = ac - 2304
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+208)) < 131073 {
		goto c
	}
	Fn8678(m, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(T+-1) {
		goto m
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 222344)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto n
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == 7 {
		goto o
	}
	d = v
p:
	if d == 0 {
		i = v
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = ag
q:
	if i == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[80])))
	if int32(uint32(p)>>16) != i {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	w = c + ah
	x = p & 65535
	y = x << 3
	*(*int64)(unsafe.Add(a, uint32(w+y+p&65528)+8)) = 0
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))) = uint8(ai)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = V
	if d != 0 {
		goto s
	}
	j = 0
t:
	if j == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[81])))
	if int32(uint32(q)>>16) != j {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	z = c + al
	A = q & 65535
	B = A << 3
	*(*int64)(unsafe.Add(a, uint32(z+B+q&65528)+8)) = 0
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))) = uint8(am)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = W
	if d != 0 {
		goto v
	}
	k = 0
w:
	if k == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[82])))
	if int32(uint32(r)>>16) != k {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	C = c + ap
	D = r & 65535
	E = D << 3
	*(*int64)(unsafe.Add(a, uint32(C+E+r&65528)+8)) = 0
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))) = uint8(aq)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = h
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = X
	if d != 0 {
		goto y
	}
	l = 0
z:
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[83])))
	if int32(uint32(s)>>16) != l {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	F = c + at
	G = s & 65535
	H = G << 3
	*(*int64)(unsafe.Add(a, uint32(F+H+s&65528)+8)) = 0
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))) = uint8(au)
A:
	I = 0
	a8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto B
	}
	f = I
C:
	if f == 0 {
		n = I
		goto D
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	n = aw
D:
	if n == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[84])))
	if int32(uint32(t)>>16) != n {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	J = c + ax
	K = t & 65535
	L = 3
	N = K << (uint(L) % 32)
	a9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(J+N+t&65528)+8)) = a9
	*(*uint8)(unsafe.Add(a, uint32(J+K+N&524224))) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < uint32(L) {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	O = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a1 == 7 {
		goto E
	}
	g = O
F:
	if g == 0 {
		o = O
		goto G
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	o = az
G:
	if o == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[85])))
	if int32(uint32(u)>>16) != o {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	P = c + aA
	Q = u & 65535
	R = 3
	S = Q << (uint(R) % 32)
	bb = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(P+S+u&65528)+8)) = bb
	*(*uint8)(unsafe.Add(a, uint32(P+Q+S&524224))) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < uint32(R) {
		goto b
	}
	Fn10056(m, g)
	a = m.M
b:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	m.G0 = b + 2304
	return
m:
	if T == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	af = Fn10003(m, b+192)
	a = m.M
	if af == 0 {
		goto e
	}
	goto d
n:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d = base.I32_trunc_sat_f64_u(h)
	goto p
f:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aJ
	Fn9166(m, b+2288, b+176, 128016, b+160, 2954040, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto r
s:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = ak
	goto t
g:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn9166(m, b+2288, b+144, 128040, b+128, 2954112, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
v:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = ao
	goto w
h:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn9166(m, b+2288, b+112, 222304, b+96, 2954184, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto x
y:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = as
	goto z
i:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn9166(m, b+2288, b+80, 222320, b+64, 2954256, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto A
B:
	f = base.I32_trunc_sat_f64_u(a8)
	goto C
j:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	Fn9166(m, b+2288, b+48, 128016, b+32, 2954328, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto k
E:
	g = base.I32_trunc_sat_f64_u(ba)
	goto F
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9166(m, b+2288, b+16, 128040, b, 2954400, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, r, c, f, ab, g, n, ac, s, t, u, ad, ae int32
	var af, v, h, ag, i, o, ah, w, x, y, ai, aj, ak, z, e, al int32
	var j, p, am, A, B, C, D, an, E, k, ao, l, q, ap, F, G int32
	var H, aq, ar, as, at, au, av, aw, ax, ay int32
	var d, az, aA, aB, aC, I, J, K, L, aD, aE, N, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, O, P, aN, Q, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, R, S, aY, aZ, a0, a1, a2, a3, a4, a5, T, U, a6, a7 int64
	var V int64
	var a8, a9, W, X, ba, bb, bc, bd, be, bf float64
	Y = m.G0
	b = Y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == 7 {
		goto k
	}
	f = r
l:
	if f == 0 {
		g = r
		goto m
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ab
m:
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[86])))
	if int32(uint32(n)>>16) != g {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + ac
	t = n & 65535
	u = t << 3
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aA
	a9 = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = a9
n:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	L = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	Fn9870(m, b+288, b+224, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(N+-1) {
		goto o
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto d
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto p
	}
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9166(m, b+336, b+16, 145296, b, 3447888, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
q:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2432
	return
a:
	return
k:
	f = base.I32_trunc_sat_f64_u(a8)
	goto l
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	Fn9162(m, b+2416, b+240, 264544, 3447456)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto n
p:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	v = 0
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 7 {
		goto r
	}
	h = v
s:
	if h == 0 {
		i = v
		goto t
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ag
t:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[87])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + ah
	x = o & 65535
	y = x << 3
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aK
	bb = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bb
u:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn10157(m, b+304, b+144, 128016, 3447600)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if ak == 0 {
		goto v
	}
	z = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto w
	}
	e = z
x:
	if e == 0 {
		j = z
		goto y
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	j = al
y:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[88])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	am = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + am
	B = p & 65535
	C = 3
	D = B << (uint(C) % 32)
	bd = *(*float64)(unsafe.Add(a, uint32(b)+304))
	*(*float64)(unsafe.Add(a, uint32(A+D+p&65528)+8)) = bd
	*(*uint8)(unsafe.Add(a, uint32(A+B+D&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(C) {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aT
	E = 0
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU == 7 {
		goto z
	}
	k = E
A:
	if k == 0 {
		l = E
		goto B
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ao
B:
	if l == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[89])))
	if int32(uint32(q)>>16) != l {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + ap
	G = q & 65535
	H = G << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aV
	bf = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = bf
j:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	Fn9881(m, b+2416, b+80, b+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	as = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if as == 0 {
		goto C
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn9166(m, b+2416, b+48, 145296, b+32, 3447816, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
o:
	if N == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	af = Fn10003(m, b+176)
	a = m.M
	if af == 0 {
		goto e
	}
	goto d
r:
	h = base.I32_trunc_sat_f64_u(ba)
	goto s
f:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	Fn9162(m, b+2416, b+160, 245536, 3447528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto u
C:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e = base.I32_trunc_sat_f64_u(bc)
	goto x
g:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	Fn9166(m, b+2416, b+128, 262248, b+112, 3447672, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
z:
	k = base.I32_trunc_sat_f64_u(be)
	goto A
i:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	Fn9162(m, b+2416, b+96, 290696, 3447744)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, J, K, L, N, p, e, q, O, P, r, s, Q, R, h, t int64
	var S, T, U, V, W, X, Y, u, Z, aa, v, ab, ac, ad, w, ae int64
	var af, ag, ah int64
	var ai, b, aj, x, ak, al, c, y, i, am, an, ao, ap, aq, ar, as int32
	var f, j, z, at, au, k, av, aw, ax, ay, A, B, C, az, aA int32
	var aB, D, E, F, l, aC, G, H, aD, g, n, I, d float64
	o = 0
	ai = m.G0
	b = ai - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn8720(m, b+256, b+176)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	x = b + 240
	ak = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(b+160)))
	i = y + base.I32_trunc_sat_f64_u(aB)
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if am == ak {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if an != 0 {
		goto k
	}
j:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
b:
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(x))) = P
	m.G0 = c + 16
	r = 4680702363302887424
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	Fn9224(m, b+288, b+144, b+128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+288))
	h = *(*int64)(unsafe.Add(a, uint32(b)+296))
	t = h & 4294967295
	if t != 0 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn9586(m, l0, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	m.G0 = b + 304
	return
a:
	return
k:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = *(*int64)(unsafe.Add(a, uint32(y+ao)))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(c))) = q
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(c))) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn9998(m, c, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
m:
	Fn10017(m, 42, 86944)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 86872)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if t != 6 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9870(m, b+224, b+112, b+96, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+224))
	F = float64(0)
	f = base.F64_gt(E, F) | base.F64_lt(E, F)
e:
	l = float64(0)
	j = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if j&-129 == 67 {
		d = l
		goto c
	}
	if j < 6 {
		d = l
		goto c
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aC) == 0) != 0 {
		d = l
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ab
	z = base.I32_wrap_i64(v)
	if z == 7 {
		goto f
	}
	if z != 33 {
		goto p
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	Fn8776(m, b+288, b+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(w+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+288))
	H = float64(0)
	k = base.F64_gt(G, H) | base.F64_lt(G, H) ^ 1
g:
	g = base.F64_convert_i32_u(k)
h:
	n = float64(0)
	if base.F64_gt(g, n)|base.F64_lt(g, n) != 0 {
		goto r
	}
	I = float64(1)
s:
	d = I
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_s(d)
t:
	if C&f != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(f)
	goto l
o:
	if base.B2i32(u == 0) != 0 {
		f = 0
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	as = Fn10003(m, b+64)
	a = m.M
	f = as
	goto e
f:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+base.I32_trunc_sat_f64_u(aD))+4)))
	g = base.F64_convert_i32_u(ay & 1)
	goto h
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	Fn9295(m, b+272, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aw != 7 {
		g = float64(0)
		goto h
	}
	goto f
q:
	if base.B2i32(w == 0) != 0 {
		k = 1
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	au = Fn10003(m, b+32)
	a = m.M
	k = base.B2i32(au == 0)
	goto g
r:
	I = n
	goto s
i:
	if base.F64_lt(d, float64(0)) != 0 {
		goto u
	}
	A = 2147483647
v:
	if base.F64_ne(d, d) != 0 {
		goto w
	}
	B = A
x:
	C = B
	goto t
u:
	A = -2147483648
	goto v
w:
	B = 0
	goto x
}
func Fn8937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, T, g, l, U, V, h, n, W, X, o, p, q, Y int32
	var Z, aa, f, r, s, ab, ac, ad, j, t, ae, u, af, ag, ah, ai int32
	var v, aj, d, ak, al, am, i int32
	var an, ao, ap, aq, ar, as, at, au, w, av, aw, ax, ay, az, aA, aB int64
	var aC, x, aD, aE, aF, aG, aH, aI, aJ, aK, y, z, A, B, aL, aM int64
	var C, D, E, aN, aO, aP, aQ, F, G, H, aR, aS, aT, aU, I, aV int64
	var aW, aX, J, aY, aZ, a0, K, a1, a2, a3, a4, a5, a6, a7, a8 int64
	var e, L, N, a9, ba, bb, bc, bd, be, bf, k, O, P, Q, c float64
	_ = ak
	R = m.G0
	b = R - 432
	m.G0 = b
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	e = float64(-1)
	S = Fn10148(m, b+368, b+352)
	a = m.M
	if S == -1 {
		c = e
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	T = Fn10148(m, b+336, b+320)
	a = m.M
	if T == 1 {
		goto i
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w != 1 {
		goto l
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(L, L) != 0 {
		goto d
	}
g:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x != 1 {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(N, N) != 0 {
		goto e
	}
	c = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 432
	return
i:
	c = float64(1)
	goto a
b:
	c = float64(0)
	goto a
d:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K != 1 {
		goto n
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = base.F64_ne(P, P)
h:
	if i != 0 {
		goto o
	}
	Q = float64(1)
p:
	c = Q
	goto a
l:
	g = base.I32_wrap_i64(w)
	l = g & -129
	if l != 67 {
		goto q
	}
	if l == 67 {
		goto r
	}
q:
	if g != g {
		goto d
	}
	if g != 4 {
		goto g
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	U = Fn10146(m, b+304, b+288)
	a = m.M
	if U != 0 {
		goto d
	}
	goto g
r:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	V = Fn10130(m, b+272, b+256)
	a = m.M
	if V != 0 {
		goto g
	}
	goto d
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	a9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	o = Fn10151(m, b+176, b+160)
	a = m.M
	if o != 2 {
		f = o
		goto f
	}
	p = 0
	if B == 2 {
		f = p
		goto f
	}
	if B&4294967167 != 67 {
		f = p
		goto f
	}
	q = base.I32_trunc_sat_f64_u(a9)
	if q != 0 {
		goto s
	}
	f = 1
f:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ba = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	r = Fn10151(m, b+144, b+128)
	a = m.M
	if r != 2 {
		j = r
		goto j
	}
	if E == 2 {
		goto b
	}
	if E&4294967167 != 67 {
		goto b
	}
	s = base.I32_trunc_sat_f64_u(ba)
	if s != 0 {
		goto t
	}
	j = 1
j:
	t = 0
	if base.B2i32(y&4294967295 == 1)&base.B2i32(f != t)^1|base.B2i32(j == t) != 0 {
		goto b
	}
	if y == 1 {
		u = l1
		goto u
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	Fn9067(m, b+416, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	u = b + 416
u:
	bb = *(*float64)(unsafe.Add(a, uint32(u)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(F) != 4 {
		goto v
	}
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9067(m, b+416, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	if I == 4 {
		J = I
		goto w
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn9067(m, b+400, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+408)))
	J = aX
w:
	if base.I32_wrap_i64(J) != 4 {
		goto k
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+392)))
	if aY != 4 {
		goto k
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+384))
	bd = *(*float64)(unsafe.Add(a, uint32(b)+400))
	Fn9010(m, b+416, 3, bc, bd)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = be
x:
	O = base.F64_div(float64(1), bb)
	if base.F64_lt(k, float64(0)) != 0 {
		goto y
	}
	if base.F64_lt(O, float64(0)) != 0 {
		c = e
		goto a
	}
y:
	if base.F64_lt(O, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto i
	}
	goto b
m:
	h = base.I32_wrap_i64(x)
	n = h & -129
	if n != 67 {
		goto z
	}
	if n == 67 {
		goto A
	}
z:
	if h != h {
		c = e
		goto a
	}
	if h != 4 {
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	W = Fn10146(m, b+240, b+224)
	a = m.M
	if W == 0 {
		goto e
	}
	c = e
	goto a
A:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	X = Fn10130(m, b+208, b+192)
	a = m.M
	if X == 0 {
		c = e
		goto a
	}
	goto e
s:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+q)))
	f = base.B2i32(aa == Y)
	goto f
t:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+s)))
	j = base.B2i32(ad == ab)
	goto j
c:
	return
k:
	Fn10017(m, 42, 6552)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if F == 1 {
		v = l2
		goto B
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	Fn9067(m, b+416, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	v = b + 416
B:
	bf = *(*float64)(unsafe.Add(a, uint32(v)))
	k = base.F64_div(float64(1), bf)
	goto x
n:
	d = base.I32_wrap_i64(K)
	ak = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto C
	}
	if d&-129 == 67 {
		a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
		al = Fn10130(m, b+16, b)
		a = m.M
		i = base.B2i32(al == 0)
		goto h
	}
C:
	if d != d {
		goto b
	}
	if d == 4 {
		a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = a6
		a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
		a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
		am = Fn10146(m, b+48, b+32)
		a = m.M
		i = base.B2i32(am != 0)
		goto h
	}
	i = 0
	goto h
o:
	Q = float64(0)
	goto p
}
func Fn9179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, aq, ar, as, at, au, av, aw, ax, B, g, R, ay, az, aA, S int64
	var aB, aC, aD, aE, i, T, C, U, aF, aG, aH, aI, aJ, aK, aL, V int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, b, h, aW, j, c, aX, r, s, W, X, Y, p, D, Z, aa int32
	var E, e, aY, aZ, a0, t, u, F, G, H, ab, ac, a1, a2, I, a3 int32
	var a4, a5, q, d, ad, k, a6, a7, a8, a9, ae, ba, af, v, ag, bb int32
	var w, x, J, ah, ai, aj, ak, K, bc, bd, be, al, y, bf, am, L int32
	var bg, bh, bi int32
	var bj, l, z, N, an, bk, n, O, ao, A, f, P, ap, o float64
	Q = 0
	aV = m.G0
	b = aV - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = base.I32_wrap_i64(aq)
	if uint32(h+-92) <= 4294967283 {
		goto t
	}
	aW = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = j + base.I32_trunc_sat_f64_u(bj)
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(j+(aX-r)+-4)))
	if s < aW {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < W {
		e = W
		goto e
	}
	if 83 <= uint32(h) {
		goto u
	}
	p = 1
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < D {
		goto v
	}
	if s < r {
		goto d
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(s-r), base.F64_convert_i32_u(p)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto h
	}
	E = base.I32_trunc_sat_f64_s(l)
w:
	if -1 < E {
		e = E
		goto e
	}
d:
	Fn10017(m, 42, 52488)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 52456)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4676504427908038656
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto x
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar&4294967167 != 67 {
		goto y
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
z:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
x:
	a0 = 0
	t = Fn10106(m, a0, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(t)
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	F = u + t
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(e) {
		I = u
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(e) {
		I = u
		goto i
	}
	if uint32(G) < uint32(H) {
		goto A
	}
	ab = H
B:
	ac = (ab - e) << 3
	if ac == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, u+a1+e<<3, int32(0), ac)
C:
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = a2
i:
	*(*int32)(unsafe.Add(a, uint32(I+t))) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3-a4+j+-4)))
	if a5 < 0 {
		goto j
	}
	if e == 0 {
		goto j
	}
	q = h & 255
	d = 0
D:
	if 80 < q {
		goto E
	}
	if q == 67 {
		goto k
	}
	if base.B2i32(q == 72) == 0 {
		goto l
	}
	z = base.F64_convert_i32_s(d)
	if -1 < d {
		k = d
		goto F
	}
	if base.F64_gt(z, float64(0)) != 0 {
		goto G
	}
	ad = 0
H:
	k = ad
F:
	if 2147483646 < uint32(k) {
		goto m
	}
	if base.F64_ne(z, base.F64_convert_i32_u(k)) != 0 {
		goto m
	}
	N = float64(0)
	B = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(a6) <= uint32(k) {
		n = N
		i = B
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a7) <= uint32(k) {
		n = N
		i = B
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+a8+k<<3)))
	if g == 0 {
		n = N
		i = B
		goto b
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	n = base.F64_reinterpret_i64(g)
	i = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = n
	o = z
g:
	if -1 < d {
		y = d
		goto J
	}
	if base.F64_gt(o, float64(0)) != 0 {
		goto K
	}
	al = 0
L:
	y = al
J:
	if 2147483646 < uint32(y) {
		goto n
	}
	if base.F64_ne(o, base.F64_convert_i32_u(y)) != 0 {
		goto n
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	Fn10112(m, t, y, b+32)
	a = m.M
M:
	am = d + 1
	if am < d {
		goto N
	}
	L = am
O:
	if L < e {
		d = L
		goto D
	}
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9192(m, l0, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.G0 = b + 336
	return
u:
	if !(85 <= uint32(h)) {
		p = 2
		goto f
	}
	if !(87 <= uint32(h)) {
		p = 4
		goto f
	}
	if h == 90 {
		goto P
	}
	X = 8
Q:
	if h == 89 {
		goto R
	}
	Y = X
S:
	p = Y
	goto f
P:
	X = 4
	goto Q
R:
	Y = 2
	goto S
v:
	if s < D*p+r {
		goto d
	}
	e = D
	goto e
h:
	if base.F64_lt(l, float64(0)) != 0 {
		goto T
	}
	Z = 2147483647
U:
	if base.F64_ne(l, l) != 0 {
		goto V
	}
	aa = Z
W:
	E = aa
	goto w
T:
	Z = -2147483648
	goto U
V:
	aa = 0
	goto W
y:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	Fn9072(m, b+304, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		goto z
	}
a:
	return
A:
	ab = G
	goto B
l:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	ap = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn9290(m, b+272, b+112, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	o = ap
	goto g
X:
	O = base.F64_convert_i32_s(d)
	if -1 < d {
		v = d
		goto Y
	}
	if base.F64_gt(O, float64(0)) != 0 {
		goto Z
	}
	af = 0
aa:
	v = af
Y:
	ao = float64(0)
	T = 0
	if base.F64_ne(O, base.F64_convert_i32_u(v)) != 0 {
		P = ao
		C = T
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != -1 {
		K = ag
		goto p
	}
	A = float64(0)
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(j+(bb-w)+-4)))
	if x < 0 {
		f = A
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < J {
		goto ab
	}
	if x < w {
		f = A
		goto c
	}
	ah = x - w
	if 0 <= ah {
		ai = ah
		goto q
	}
	f = A
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto r
	}
	K = base.I32_trunc_sat_f64_s(f)
p:
	if uint32(K) <= uint32(v) {
		P = ao
		C = T
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j+bc+v)+4)))
	P = base.F64_convert_i32_u(bd)
	C = 1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = P
	o = O
	goto g
s:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+272))
	n = bk
	i = aE
	goto b
m:
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn9290(m, b+272, b+144, b+128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto s
I:
	if g&4398046511104 == 0 {
		goto ac
	}
	ae = b + 272
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	goto s
k:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	an = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = an
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9060(m, b+288, b+176, b+160)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = an
	goto g
E:
	if q == 81 {
		goto X
	}
	if base.B2i32(q == 195) == 0 {
		goto l
	}
	goto k
G:
	ad = -1
	goto H
ac:
	n = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	i = int64(uint64(g)>>43) & 255
	goto b
Z:
	af = -1
	goto aa
q:
	f = base.F64_convert_i32_u(ai)
	goto c
ab:
	if x < J+w {
		f = A
		goto c
	}
	ai = J
	goto q
r:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ad
	}
	aj = 2147483647
ae:
	if base.F64_ne(f, f) != 0 {
		goto af
	}
	ak = aj
ag:
	K = ak
	goto p
ad:
	aj = -2147483648
	goto ae
af:
	ak = 0
	goto ag
K:
	al = -1
	goto L
n:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = o
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	Fn9292(m, b+272, b+80, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto M
N:
	L = 2147483647
	goto O
}
func Fn9253(m *base.Module) int32 {
	a := m.M
	var bc, bd, b, i, X, n, f, be, bf, bg, bh, bi, bj, bk, Y, u int32
	var v, Z, E, o, j, F, bl, aa, ab, bm, bn, bo, ac, bp, bq, br int32
	var bs, bt, G, c, g, ad, ae, H, h, p, af, bu, bv, ag, ah, I int32
	var w, bw, bx, by, bz, bA, bB, bC, bD, ai, aj, ak, al, d, bE, bF int32
	var bG, am, an, bH, ao, ap, J, q, x, aq, bI, bJ, ar, as, e, at int32
	var au, K, L, y, bK, r, bL, N, O, bM, av, aw, ax, ay, az, z int32
	var aA, P, A, s, bN, bO, aB, bP, bQ, bR, aC, aD, aE, aF, bS, bT int32
	var aG, t, k, aH, bU, bV, bW, aI, aJ, aK, aL, bX, bY, aM, Q, bZ int32
	var l, b0, b1, b2, aN, R, aO, b3, b4, b5, B int32
	var aP, aQ, aR, aS, aT, aU, b6, aV, aW, aX, aY, C, aZ, b7, a0, a1 int64
	var D, a2, b8, a3, a4, a5, a6, a7, a8 int64
	var b9, ca, cb, a9, S, cc, cd, ce, ba, T, U, V, cf, cg, ch, ci float64
	var bb, W float64
	_, _, _, _, _, _, _, _, _, _, _ = bc, bf, bi, by, bB, bL, bM, bQ, bS, bU, bX
	bc = 0
	aP = 0
	bd = m.G0
	b = bd - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	if X <= i {
		o = i
		j = -1
		goto f
	}
	n = -1
	f = i
u:
	be = *(*int32)(unsafe.Add(a, _consts[91]))
	if be <= f {
		Y = -1
		goto g
	}
	b9 = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(b9, float64(0)) != 0 {
		goto v
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, _consts[93]))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+base.I32_trunc_sat_f64_u(ca)+f<<1)+4)))
	u = bh
w:
	if u == -1 {
		goto h
	}
	if u == 125 {
		goto h
	}
	v = f + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = v
	if n == -1 {
		goto x
	}
	Z = n
y:
	if u == 61 {
		goto z
	}
	E = n
A:
	if v < X {
		n = E
		f = v
		goto u
	}
	o = v
	j = E
f:
	if j == -1 {
		goto B
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	aR = 4673025573117755392
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	F = Fn8927(m, i, j, b+176)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if F == -1 {
		goto C
	}
	aa = j + 1
	if F == 0 {
		G = aa
		goto i
	}
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	aT = 4679756233547186176
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	ab = Fn8927(m, aa, o, b+160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ab == -1 {
		goto D
	}
	if F == 2 {
		goto E
	}
	a9 = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = a9
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	bn = Fn9487(m, ab, b+144)
	a = m.M
	B = bn
b:
	m.G0 = b + 320
	return B
h:
	o = f
	j = n
	goto f
g:
	u = Y
	goto w
v:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, _consts[93]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+base.I32_trunc_sat_f64_u(cb)+f)+4)))
	Y = bk
	goto g
x:
	Z = f
	goto y
z:
	E = Z
	goto A
C:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = 4673040966280544256
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn9243(m, b, b+112)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = 4673106936978210816
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn9243(m, b, b+80)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if g < 1 {
		goto c
	}
	ad = c + 26896
	ae = c + 26900
	H = o - G
	h = 0
H:
	if H < 1 {
		goto I
	}
	p = 0
J:
	af = h + p
	if af < 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if bu <= af {
		goto j
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ae+h+p))))
	I = bv
K:
	switch I + -59 {
	case 0, 2:
		goto d
	default:
	}
	w = G + p
	bw = *(*int32)(unsafe.Add(a, _consts[91]))
	if bw <= w {
		ak = -1
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, _consts[91]))
	if bx <= w {
		ai = -1
		goto k
	}
	cc = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(cc, float64(0)) != 0 {
		goto M
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*float64)(unsafe.Add(a, _consts[93]))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(cd)+w<<1)+4)))
	aj = bA
N:
	ak = aj
L:
	if I != ak {
		goto d
	}
	al = p + 1
	if al < H {
		p = al
		goto J
	}
I:
	ba = math.Float64frombits(uint64(0x7ff8000000000000))
	d = h + H
	if d < 0 {
		T = ba
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if bE <= d {
		T = ba
		goto l
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ad+d)+4)))
	T = base.F64_convert_i32_u(bF)
l:
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	aZ = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	bG = Fn10151(m, b+64, b+48)
	a = m.M
	switch bG {
	case 0, 2:
		goto d
	default:
	}
	if d < -1 {
		goto m
	}
	am = d + 1
	a0 = base.I64_extend_i32_u(am)
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	if a1 <= a0 {
		goto O
	}
	an = ad + am
P:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	J = bH
Q:
	if g <= d+2 {
		y = 0
		goto n
	}
	q = d
	x = 0
R:
	aq = q + 2
	if aq < 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if bI <= aq {
		goto o
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+26902+q))))
	e = bJ
S:
	if e == 59 {
		y = x
		goto n
	}
	if J != 103 {
		goto T
	}
	at = e + -48
	if uint32(at) < 10 {
		K = at
		goto p
	}
	if 5 < uint32(e+-97) {
		goto U
	}
	K = e + -87
p:
	L = K + x<<4
V:
	if q+3 < g {
		q = q + 1
		x = L
		goto R
	}
	y = L
n:
	if J != 103 {
		goto W
	}
	bK = m.G0
	r = bK - 16
	m.G0 = r
	cf = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_ne(cf, float64(0)) != 0 {
		goto X
	}
	Fn8849(m, r)
	a = m.M
X:
	bL = 0
	N = *(*int32)(unsafe.Add(a, _consts[96]))
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	if O < 1 {
		Q = N
		goto q
	}
	bM = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, _consts[95]))
	aw = base.I32_trunc_sat_f64_u(cg)
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto Y
	}
	ay = ax
Z:
	az = av + ay
	z = N
	aA = O
	P = az + O<<2
	A = az
	s = -1
aa:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if int32(uint32(y)>>(uint(bN)%32))&1 == 0 {
		goto ab
	}
	if s == -1 {
		goto ac
	}
	t = z
	k = s
e:
	aH = aA + -1
	if aH != 0 {
		z = t
		aA = aH
		P = P + 1
		A = A + 4
		s = k
		goto aa
	}
	if k == -1 {
		Q = t
		goto q
	}
	Fn8835(m, r, 1)
	a = m.M
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, _consts[96]))
	ci = *(*float64)(unsafe.Add(a, _consts[98]))
	aI = bW<<3 + base.I32_trunc_sat_f64_u(ci)
	aJ = 2147483647
	if uint32(aI) < uint32(aJ) {
		goto ad
	}
	aK = aJ
ae:
	aL = bV + aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(aL))) = k
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[96]))
	aM = bY + 1
	*(*int32)(unsafe.Add(a, _consts[96])) = aM
	Q = aM
q:
	m.G0 = r + 16
	B = Q - N
	goto b
B:
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = 4673065155536355328
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	ac = Fn8927(m, i, o, b+96)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ac == -1 {
		G = i
		goto i
	}
	bq = 0
	br = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if br&128 == bq {
		goto G
	}
	bs = Fn8833(m, ac)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		B = bs
		goto b
	}
a:
	return 0
D:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = 4673054160420077568
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn9243(m, b, b+128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = float64(1)
	goto F
c:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = 4673054160420077568
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9243(m, b, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto c
d:
	if g <= h {
		R = h
		goto r
	}
	l = h
ag:
	bb = math.Float64frombits(uint64(0x7ff8000000000000))
	if l < 0 {
		W = bb
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if b0 <= l {
		W = bb
		goto s
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+l))))
	W = base.F64_convert_i32_u(b1)
s:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	a2 = 4633500329122463744
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	b2 = Fn10151(m, b+32, b+16)
	a = m.M
	switch b2 {
	case 0, 2:
		goto ah
	default:
		R = l
	}
r:
	aO = R + 1
	if aO < g {
		h = aO
		goto H
	}
	goto af
j:
	S = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(S, float64(0)) != 0 {
		goto ai
	}
	ag = 2147483647
aj:
	if base.F64_ne(S, S) != 0 {
		goto ak
	}
	ah = ag
al:
	I = ah
	goto K
ai:
	ag = -2147483648
	goto aj
ak:
	ah = 0
	goto al
k:
	aj = ai
	goto N
M:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*float64)(unsafe.Add(a, _consts[93]))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+base.I32_trunc_sat_f64_u(ce)+w)+4)))
	ai = bD
	goto k
m:
	U = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(U, float64(0)) != 0 {
		goto am
	}
	ao = 2147483647
an:
	if base.F64_ne(U, U) != 0 {
		goto ao
	}
	ap = ao
ap:
	J = ap
	goto Q
O:
	if a1 <= a0 {
		goto m
	}
	an = c + d + 26897
	goto P
am:
	ao = -2147483648
	goto an
ao:
	ap = 0
	goto ap
o:
	V = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(V, float64(0)) != 0 {
		goto aq
	}
	ar = 2147483647
ar:
	if base.F64_ne(V, V) != 0 {
		goto as
	}
	as = ar
at:
	e = as
	goto S
aq:
	ar = -2147483648
	goto ar
as:
	as = 0
	goto at
T:
	L = x*10 + e + -48
	goto V
U:
	if uint32(e+-65) < 6 {
		goto au
	}
	au = -1
av:
	K = au
	goto p
au:
	au = e + -55
	goto av
W:
	if j != -1 {
		goto c
	}
	bZ = Fn9486(m, y)
	a = m.M
	B = bZ
	goto b
Y:
	ay = aw
	goto Z
ab:
	aB = -1
	if s == aB {
		t = z
		k = aB
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn8835(m, r, 1)
	a = m.M
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[96]))
	ch = *(*float64)(unsafe.Add(a, _consts[98]))
	aC = bR<<3 + base.I32_trunc_sat_f64_u(ch)
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto aw
	}
	aE = aD
ax:
	aF = av + aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = s
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[96]))
	aG = bT + 1
	*(*int32)(unsafe.Add(a, _consts[96])) = aG
	t = aG
	k = -1
	goto e
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	t = z
	k = bO
	goto e
aw:
	aE = aC
	goto ax
ad:
	aK = aI
	goto ae
t:
	R = g
	goto r
ah:
	aN = l + 1
	if g != aN {
		l = aN
		goto ag
	}
	goto t
	goto t
}
func Fn9353(m *base.Module) int32 {
	b := m.M
	var W, a, e, X, Y, Z, c, d, f, g, h, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, i int32
	var j, k, l, n, o, ao, p, q, r, s, ap, aq, t, u, v, w int64
	var ar, as, x, y, z, A, at, au, B, C, D, E, av, aw, F, G int64
	var H, I, ax, ay, J, K, L, N, az, aA, O, P, Q, R, aB, aC int64
	var S, T, aD, aE, aF, aG, U, V, aH, aI, aJ, aK int64
	_ = ak
	W = m.G0
	a = W - 816
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[100]))
	if e != 0 {
		i = e
		goto b
	}
	X = 0
	Y = *(*int32)(unsafe.Add(b, _consts[0]))
	Z = int32(*(*uint8)(unsafe.Add(b, _consts[101])))
	c = Fn10049(m, Z, 7)
	b = m.M
	d = Y + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474979856384
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[100])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(c)
	j = 4679375802523975680
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = j
	k = 4680824958849384448
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = o
	ao = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = k
	Fn9338(m, a+752, a+464, a+448, a+432, 10)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = 4678925552512401408
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = q
	r = 4680825508605198336
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = s
	ap = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aq
	Fn9338(m, a+752, a+416, a+400, a+384, 10)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = 4676645165396393984
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = u
	v = 4680826058361012224
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = w
	ar = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = as
	Fn9338(m, a+752, a+368, a+352, a+336, 10)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = y
	z = 4680826608116826112
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = A
	at = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = au
	Fn9338(m, a+752, a+320, a+304, a+288, 10)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = 4679376902035603456
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = C
	D = 4698060834406924288
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	av = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aw
	Fn9338(m, a+752, a+272, a+256, a+240, 10)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 4679021210024017920
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = G
	H = 4698060800047185920
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	ax = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ay
	Fn9338(m, a+752, a+224, a+208, a+192, 10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	J = 4679378551303045120
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = K
	L = 4698060868766662656
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = L
	N = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	az = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aA
	Fn9338(m, a+752, a+176, a+160, a+144, 10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	Q = 4680827157872640000
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Q
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	aB = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aC
	Fn9338(m, a+752, a+128, a+112, a+96, 10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	S = 4680824409093570560
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = T
	aD = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aE
	aF = *(*int64)(unsafe.Add(b, _consts[102]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aF
	aG = *(*int64)(unsafe.Add(b, _consts[103]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aG
	Fn9338(m, a+752, a+80, a+64, a+48, 2)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = 4635329916471083008
	aj = *(*int32)(unsafe.Add(b, _consts[104]))
	if aj != 0 {
		goto e
	}
	ak = Fn9352(m)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = U
	V = 4680768334000553984
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = V
	aH = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aK
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	Fn9338(m, a+752, a+32, a+16, a, 10)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[100]))
	i = an
b:
	m.G0 = a + 816
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, l, n int32
	var o, p, q, r, s, t, e int64
	var u, v float64
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 7 {
		goto c
	}
	if c != 33 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	Fn8790(m, b+32, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(u, float64(0)) != 0 {
		goto b
	}
	Fn10017(m, 42, 87024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = k + base.I32_trunc_sat_f64_u(v)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = l | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(n)
	goto b
d:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn9295(m, b+32, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 7 {
		goto b
	}
	goto c
a:
	return
}
func Fn9586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, i, j, d, k, A, B, C, l, n, D, E, o, e, f int32
	var c, p, F, G, q, H, r, I, s, t, u, J, K, v, w, g int32
	var x, y, L, h, N, O, P, Q, R int32
	var S float64
	var T, U, V, W, X int64
	_, _, _, _, _ = C, E, F, O, Q
	z = m.G0
	b = z - 64
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		u = j
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(S) == k) == k {
		goto h
	}
d:
	Fn10017(m, 42, 86840)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 64
	return
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = R + -1
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = P + -1
	goto b
a:
	K = int32(m.ExcTag)
	X = int64(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
c:
	if u != 0 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9553(m, b+48, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
h:
	if d != 33 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn8790(m, l0, b+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	C = 0
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[105])) = n
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	if l < D {
		r = n
		goto e
	}
	E = 0
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if o <= e {
		p = e
		goto n
	}
	f = e
o:
	if f != 0 {
		goto p
	}
	c = 8
q:
	if c < o {
		f = c
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	p = c
n:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[107]))
	q = Fn8674(m, G, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[107])) = q
	if q != 0 {
		goto r
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, _consts[107]))
	s = I + r*164 + -164
	t = b + 44
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto c
r:
	H = *(*int32)(unsafe.Add(a, _consts[105]))
	r = H
	goto e
p:
	c = f << 1
	goto q
s:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = int32(X)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 44
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto f
	}
	if x == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == x {
		goto t
	}
	h = 0
u:
	if h != 0 {
		goto v
	}
	Fn66(m, g, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = h
	j = w
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = y
	goto u
}
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bl, b, L, bm, bn, bo, ak, al, v, am, an, ao, bp, h, p, bq int32
	var br, bs, N, bt, ap, O, w, bu, bv, aq, bw, bx, by, bz, ar, as int32
	var P, x, bA, bB, bC, at, bD, i, q, bE, bF, bG, Q, bH, au, R int32
	var y, bI, bJ, av, bK, bL, bM, bN, z, aw, ax, S, T, ay, bO, az int32
	var bP, bQ, bR, bS, d, aA, A, aB, aC, aD, bT, j, r, bU, bV, bW int32
	var U, bX, aE, V, B, bY, bZ, aF, b0, b1, b2, b3, aG, aH, W, C int32
	var b4, b5, b6, aI, b7, k, s, b8, b9, ca, X, cb, aJ, Y, D, cc int32
	var cd, aK, ce, cf, cg, ch, E, aL, aM, Z, aa, aN, ci, aO, ab, aP int32
	var ac, F, aQ, cj, G, H, t, aR, aS, u, ad, aT, aU, ae, aV, aW int32
	var aX, l, aY, aZ, a0, n, a1, a2, a3, a4, I, af, ag, ah, a5, ck int32
	var cl, a6, a7, a8, cm int32
	var cn, co, e, ai, a9, ba, f, bb, bc, cp, J, o, c, aj, bd, g float64
	var K float64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, be, cz, cA, cB, cC, bf, cD int64
	var cE, bg, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, bh, cQ, cR int64
	var bi, cS, cT, cU, cV, bj, cW, cX, bk int64
	_, _, _, _, _, _, _, _, _, _, _, _ = br, bw, bz, bF, bK, bN, bV, b0, b3, b9, ce, ch
	bl = m.G0
	b = bl - 64
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 7 {
		goto y
	}
	if L == 67 {
		goto d
	}
	if L != 0 {
		goto i
	}
	Fn10017(m, 42, 7160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 7160)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP != 0 {
		goto A
	}
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l3))) = bg
A:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF&4294967167 != 67 {
		goto B
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
C:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cL
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR != 1 {
		goto D
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
E:
	e = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(e, e) != 0 {
		goto F
	}
	f = math.Float64frombits(uint64(0x7ff0000000000000))
b:
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bh != 195 {
		bc = bb
		bk = bh
		goto j
	}
	aA = d + base.I32_trunc_sat_f64_u(bb)
	A = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = A << 1
	aC = aB + 6
	if uint32(aC) < 8193 {
		goto G
	}
	aD = 67
	bT = m.G0
	j = bT - 32
	m.G0 = j
	r = aC
k:
	bU = *(*int32)(unsafe.Add(a, _consts[108]))
	if bU != 0 {
		goto H
	}
	Fn10023(m)
	a = m.M
	goto k
i:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cq&4294967167 != 67 {
		goto I
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
J:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cw
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bo != 195 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = ak + base.I32_trunc_sat_f64_u(co)
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	am = v << 1
	an = am + 6
	if uint32(an) < 8193 {
		goto K
	}
	ao = 67
	bp = m.G0
	h = bp - 32
	m.G0 = h
	p = an
l:
	bq = *(*int32)(unsafe.Add(a, _consts[108]))
	if bq != 0 {
		goto L
	}
	Fn10023(m)
	a = m.M
	goto l
y:
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cn) == 0 {
		goto z
	}
	goto i
a:
	return
I:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	Fn9072(m, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto J
e:
	aw = ak + z
	*(*int32)(unsafe.Add(a, uint32(aw))) = v
	if v == 0 {
		goto M
	}
	ax = 4
	S = aw + ax
	T = al + ax
	ay = v
N:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bO)
	az = ay + -1
	if az != 0 {
		S = S + 2
		T = T + 1
		ay = az
		goto N
	}
M:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(z)
	goto d
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+13)>>3))+uint32(_consts[109]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[3]))))
	P = ar * 12
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5])))
	if uint32(bA) <= uint32(x) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = x + as
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	bC = 67
	*(*uint8)(unsafe.Add(a, uint32(bB+int32(uint32(x)>>4)))) = uint8(bC)
	z = x
	goto e
P:
	z = aq
	goto e
Q:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bx
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	cA = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cA) >> 20)
	by = *(*int32)(unsafe.Add(a, _consts[112]))
	bz = Fn9991(m, by, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = w + ap
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(w)>>4)))) = uint8(ao)
	aq = w
	goto m
L:
	br = 0
	cx = *(*int64)(unsafe.Add(a, _consts[113]))
	cy = *(*int64)(unsafe.Add(a, _consts[114]))
	be = cx + cy
	cz = Fn10050(m)
	a = m.M
	if be < cz {
		goto S
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	Fn10051(m, be)
	a = m.M
S:
	if !(uint32(p) < 8193) {
		bs = Fn10052(m, p, ao)
		a = m.M
		aq = bs
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[109]))))
	bt = Fn10048(m, N)
	a = m.M
	if bt == 0 {
		goto Q
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[3]))))
	O = N * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(bu) <= uint32(w) {
		p = ap
		goto l
	}
	goto R
O:
	at = 67
	bD = m.G0
	i = bD - 32
	m.G0 = i
	q = as
n:
	bE = *(*int32)(unsafe.Add(a, _consts[108]))
	if bE != 0 {
		goto T
	}
	Fn10023(m)
	a = m.M
	goto n
U:
	z = av
	goto e
V:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bL
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	cE = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(cE) >> 20)
	bM = *(*int32)(unsafe.Add(a, _consts[112]))
	bN = Fn9991(m, bM, 33555012, i)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = i + 32
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = y + au
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(y)>>4)))) = uint8(at)
	av = y
	goto o
T:
	bF = 0
	cB = *(*int64)(unsafe.Add(a, _consts[113]))
	cC = *(*int64)(unsafe.Add(a, _consts[114]))
	bf = cB + cC
	cD = Fn10050(m)
	a = m.M
	if bf < cD {
		goto X
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	Fn10051(m, bf)
	a = m.M
X:
	if !(uint32(q) < 8193) {
		bG = Fn10052(m, q, at)
		a = m.M
		av = bG
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[109]))))
	bH = Fn10048(m, Q)
	a = m.M
	if bH == 0 {
		goto V
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[3]))))
	R = Q * 12
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	if uint32(bI) <= uint32(y) {
		q = au
		goto n
	}
	goto W
B:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	Fn9072(m, b+48, b+16)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto C
D:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	Fn9062(m, b+48, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto E
F:
	ai = float64(0)
	if base.F64_gt(e, ai)|base.F64_lt(e, ai) != 1 {
		f = ai
		goto b
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		f = e
		goto b
	}
	a9 = float64(0)
	ba = base.F64_trunc(e)
	if base.F64_eq(ba, a9) != 0 {
		f = a9
		goto b
	}
	f = ba
	goto b
j:
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = base.I32_trunc_sat_f64_u(cp)
	aP = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	ac = base.I32_trunc_sat_f64_u(bc)
	F = d + ac
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if aQ != -1 {
		l = aQ
		goto p
	}
	J = float64(0)
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d+(cj-G)+-4)))
	if H < 0 {
		c = J
		goto c
	}
	t = base.I32_wrap_i64(bk)
	if 83 <= t {
		goto Y
	}
	u = 1
f:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < ad {
		goto Z
	}
	if H < G {
		c = J
		goto c
	}
	o = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(u)))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ae = base.I32_trunc_sat_f64_s(o)
aa:
	if ae < 0 {
		c = J
		goto c
	}
	aV = ae
ab:
	c = base.F64_convert_i32_u(aV)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto r
	}
	l = base.I32_trunc_sat_f64_s(c)
p:
	aj = float64(-1)
	if aP < l {
		K = aj
		goto g
	}
	aY = aP - l
	if base.F64_lt(f, base.F64_convert_i32_s(aY)) == 0 {
		n = aY
		goto s
	}
	bd = float64(0)
	if base.F64_lt(f, bd) != 0 {
		goto ac
	}
	g = f
ad:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto t
	}
	n = base.I32_trunc_sat_f64_s(g)
s:
	if n < 0 {
		K = aj
		goto g
	}
	a1 = 2147483647
	if uint32(ab) < uint32(a1) {
		goto ae
	}
	a2 = a1
af:
	a3 = 2147483647
	if uint32(ac) < uint32(a3) {
		goto ag
	}
	a4 = a3
ah:
	I = n
	af = a2 + n<<1 + d + 4
ai:
	if l < 1 {
		a8 = n
		goto aj
	}
	ag = a4 + d + 4
	ah = af
	a5 = l
ak:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ck != cl {
		goto al
	}
	a6 = 2
	a7 = a5 + -1
	if a7 != 0 {
		ag = ag + a6
		ah = ah + a6
		a5 = a7
		goto ak
	}
	a8 = I
aj:
	K = base.F64_convert_i32_u(a8)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 64
	return
h:
	aL = d + E
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	if A == 0 {
		goto am
	}
	aM = 4
	Z = aL + aM
	aa = aA + aM
	aN = A
an:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ci)
	aO = aN + -1
	if aO != 0 {
		Z = Z + 2
		aa = aa + 1
		aN = aO
		goto an
	}
am:
	bc = base.F64_convert_i32_u(E)
	bk = 67
	goto j
G:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB+13)>>3))+uint32(_consts[109]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[3]))))
	W = aG * 12
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(b4) <= uint32(C) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = C + aH
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	b6 = 67
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(C)>>4)))) = uint8(b6)
	E = C
	goto h
ap:
	E = aF
	goto h
aq:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	cT = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(cT) >> 20)
	b2 = *(*int32)(unsafe.Add(a, _consts[112]))
	b3 = Fn9991(m, b2, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = j + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = B + aE
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(B)>>4)))) = uint8(aD)
	aF = B
	goto u
H:
	bV = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[113]))
	cR = *(*int64)(unsafe.Add(a, _consts[114]))
	bi = cQ + cR
	cS = Fn10050(m)
	a = m.M
	if bi < cS {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	Fn10051(m, bi)
	a = m.M
as:
	if !(uint32(r) < 8193) {
		bW = Fn10052(m, r, aD)
		a = m.M
		aF = bW
		goto u
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[109]))))
	bX = Fn10048(m, U)
	a = m.M
	if bX == 0 {
		goto aq
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[3]))))
	V = U * 12
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(bY) <= uint32(B) {
		r = aE
		goto k
	}
	goto ar
ao:
	aI = 67
	b7 = m.G0
	k = b7 - 32
	m.G0 = k
	s = aH
v:
	b8 = *(*int32)(unsafe.Add(a, _consts[108]))
	if b8 != 0 {
		goto at
	}
	Fn10023(m)
	a = m.M
	goto v
au:
	E = aK
	goto h
av:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = cf
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	cX = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cX) >> 20)
	cg = *(*int32)(unsafe.Add(a, _consts[112]))
	ch = Fn9991(m, cg, 33555012, k)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = k + 32
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4]))) = D + aJ
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(D)>>4)))) = uint8(aI)
	aK = D
	goto w
at:
	b9 = 0
	cU = *(*int64)(unsafe.Add(a, _consts[113]))
	cV = *(*int64)(unsafe.Add(a, _consts[114]))
	bj = cU + cV
	cW = Fn10050(m)
	a = m.M
	if bj < cW {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[113])) = 0
	Fn10051(m, bj)
	a = m.M
ax:
	if !(uint32(s) < 8193) {
		ca = Fn10052(m, s, aI)
		a = m.M
		aK = ca
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[109]))))
	cb = Fn10048(m, X)
	a = m.M
	if cb == 0 {
		goto av
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[3]))))
	Y = X * 12
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	if uint32(cc) <= uint32(D) {
		s = aJ
		goto v
	}
	goto aw
Y:
	if !(85 <= uint32(t)) {
		u = 2
		goto f
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto f
	}
	if t == 90 {
		goto ay
	}
	aR = 8
az:
	if t == 89 {
		goto aA
	}
	aS = aR
aB:
	u = aS
	goto f
ay:
	aR = 4
	goto az
aA:
	aS = 2
	goto aB
q:
	if base.F64_lt(o, float64(0)) != 0 {
		goto aC
	}
	aT = 2147483647
aD:
	if base.F64_ne(o, o) != 0 {
		goto aE
	}
	aU = aT
aF:
	ae = aU
	goto aa
Z:
	if ad*u+G <= H {
		aV = ad
		goto ab
	}
	c = J
	goto c
aC:
	aT = -2147483648
	goto aD
aE:
	aU = 0
	goto aF
r:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aG
	}
	aW = 2147483647
aH:
	if base.F64_ne(c, c) != 0 {
		goto aI
	}
	aX = aW
aJ:
	l = aX
	goto p
aG:
	aW = -2147483648
	goto aH
aI:
	aX = 0
	goto aJ
t:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aK
	}
	aZ = 2147483647
aL:
	if base.F64_ne(g, g) != 0 {
		goto aM
	}
	a0 = aZ
aN:
	n = a0
	goto s
ac:
	g = bd
	goto ad
aK:
	aZ = -2147483648
	goto aL
aM:
	a0 = 0
	goto aN
ae:
	a2 = ab
	goto af
ag:
	a4 = ac
	goto ah
x:
	K = aj
	goto g
al:
	if 0 < I {
		I = I + -1
		af = af + -2
		goto ai
	}
	goto x
	goto x
}
func Fn10005(m *base.Module, l0 float64) int32 {
	var a, b int32
	if base.F64_lt(l0, float64(0)) != 0 {
		a = -2147483648
	} else {
		a = 2147483647
	}
	if base.F64_ne(l0, l0) != 0 {
		b = 0
	} else {
		b = a
	}
	return b
}
