package p281

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p280"
	"math"
	"unsafe"
)

func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3325, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 449096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264784, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3315, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 448936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264424, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, l, e, o, f, F, p, G, H, I, J, g, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, r, X, Y, Z, j, s, aa, ab, ac, k, ad, ae, af int64
	var ag, ah, ai, aj, ak, t, al, am, an, ao, u, ap, aq, ar, as, at int64
	var au, av, aw, v, w, x, ax, n, y, z, ay, az, aA, aB, aC, aD int64
	var aE, aF int64
	var aG, aH, aI, aJ, h, aK, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	e = l + l1
	aG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aG
	aH = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = l + base.I32_trunc_sat_f64_u(aI)
	F = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694493331491651584
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 727160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn9394(m, b+368, b+296, 2484960, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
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
	Fn8779(m, g, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aK))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+416, b+120, 376, 5501976)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ax = Fn9997(m, h)
	a = m.M
	n = ax
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto q
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, q, c, e, N, f, n, O, r, s, t, P, Q int32
	var u, g, R, h, o, S, v, w, x, T, i, y, U, V, z, j int32
	var W, k, p, X, A, B, C, Y, Z, aa int32
	var d, ab, ac, ad, ae, D, E, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, l, av, aw, ax, ay, az, aA, aB, aC int64
	var aD, aE, aF, aG, F, G, aH, aI, aJ, aK, H int64
	var aL, aM, aN, aO, aP, I, aQ, aR, aS float64
	J = m.G0
	b = J - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(K-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ab == 7 {
		goto g
	}
	e = q
h:
	if e == 0 {
		f = q
		goto i
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = N
i:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + O
	s = n & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	aM = *(*float64)(unsafe.Add(a, uint32(r+t+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aM
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	Fn9881(m, b+240, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	u = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aj == 7 {
		goto k
	}
	g = u
l:
	if g == 0 {
		h = u
		goto m
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = R
m:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + S
	w = o & 65535
	x = w << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	aO = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aO
n:
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	i = c + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aP
	I = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = I
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(y) & 255
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aq != 1 {
		goto e
	}
	if y&255 != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	aQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_add(I, aQ)
o:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	aB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn9933(m, b+240, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = 0
	aR = *(*float64)(unsafe.Add(a, uint32(l3)))
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aD == 7 {
		goto p
	}
	j = z
q:
	if j == 0 {
		k = z
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = W
r:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[13])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	A = c + X
	B = p & 65535
	C = B << 3
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	aS = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aS
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	Fn9881(m, b+240, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto t
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
u:
	m.G0 = b + 2384
	return
a:
	return
g:
	e = base.I32_trunc_sat_f64_u(aL)
	goto h
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	Fn9162(m, b+240, b+208, 444040, 3862320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
k:
	g = base.I32_trunc_sat_f64_u(aN)
	goto l
d:
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn9162(m, b+240, b+160, 241168, 3862392)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn9558(m, b+256, b+144, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
p:
	j = base.I32_trunc_sat_f64_u(aR)
	goto q
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn9162(m, b+240, b+32, 444040, 3862464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto s
t:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto u
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3321, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 449032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264640, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn1453(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var t, a, u, v, g, h, w, i, x, y, z, j, A, B, C, D int32
	var E, F, G, H, I, J, K, L int32
	var c, k, N, f, O, P, Q, R, S, T, U, V, d, W, X, Y int64
	var Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, n int64
	var aC, aD, o int64
	var aE, aF, p, q, r, s float64
	t = m.G0
	a = t - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(u-(a+496)) < 131073 {
		goto d
	}
	Fn8678(m, a+496)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = g + l1
	aE = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = aE
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	N = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	Fn10157(m, a+464, a+336, 149184, 5595864)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if f == 0 {
		goto e
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+464))
	i = base.I32_trunc_sat_f64_u(aF)
	if f != 7 {
		goto j
	}
	if i == 0 {
		goto e
	}
j:
	x = 0
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	z = Fn10113(m, y+6266, x)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(z)
	j = base.I32_wrap_i64(f)
	if j == 81 {
		goto k
	}
	if j != 72 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(g+i)+12))
	if A == 0 {
		goto m
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = P
	Fn10157(m, a+416, a+176, 266656, 5596080)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn9870(m, l0, a+160, a+144, a+128)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
n:
	aa = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ab
f:
	n = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(n+-1) {
		goto o
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
g:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
p:
	m.G0 = a + 2544
	return
a:
	return
h:
	aA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aB
	goto f
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	aw = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	Fn9629(m, l0, a+224, a+208, a+192)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ap
	Fn10157(m, a+400, a+64, 266656, 6305280)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	Fn9870(m, a+432, a+48, a+32, a+16)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
k:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ad
	Fn8778(m, a+368, a+320)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(l+-1) {
		goto q
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+368))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto i
	}
	goto c
m:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	W = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9195(m, l0, a+112, a+96, a+80)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto n
i:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	Fn10157(m, a+416, a+288, 266656, 5596152)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = an
	Fn9870(m, l0, a+272, a+256, a+240)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
q:
	if l == 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	E = Fn10003(m, a+304)
	b = m.M
	if E == 0 {
		goto c
	}
	goto i
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4683538553546735616
	goto p
o:
	if n == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = aD
	L = Fn10003(m, a)
	b = m.M
	if L == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn1727(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var t, a, u, v, g, h, w, i, x, y, z, j, A, B, C, D int32
	var E, F, G, H, I, J, K, L int32
	var c, k, N, f, O, P, Q, R, S, T, U, V, d, W, X, Y int64
	var Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, n int64
	var aC, aD, o int64
	var aE, aF, p, q, r, s float64
	t = m.G0
	a = t - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(u-(a+496)) < 131073 {
		goto d
	}
	Fn8678(m, a+496)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	h = g + l1
	aE = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = aE
	k = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	N = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = N
	Fn10157(m, a+464, a+336, 149184, 5596296)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if f == 0 {
		goto e
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+464))
	i = base.I32_trunc_sat_f64_u(aF)
	if f != 7 {
		goto j
	}
	if i == 0 {
		goto e
	}
j:
	x = 0
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	z = Fn10113(m, y+6268, x)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(z)
	j = base.I32_wrap_i64(f)
	if j == 81 {
		goto k
	}
	if j != 72 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(g+i)+12))
	if A == 0 {
		goto m
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = P
	Fn10157(m, a+416, a+176, 266656, 5596512)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn9870(m, l0, a+160, a+144, a+128)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
n:
	aa = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ab
f:
	n = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(n+-1) {
		goto o
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto b
	}
g:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
p:
	m.G0 = a + 2544
	return
a:
	return
h:
	aA = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aB
	goto f
c:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e
	aw = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	Fn9629(m, l0, a+224, a+208, a+192)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
e:
	Fn10017(m, 42, 97192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ap
	Fn10157(m, a+400, a+64, 266656, 6305352)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = av
	Fn9870(m, a+432, a+48, a+32, a+16)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
k:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ad
	Fn8778(m, a+368, a+320)
	b = m.M
	l = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(l+-1) {
		goto q
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+368))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto i
	}
	goto c
m:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	W = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	Fn9195(m, l0, a+112, a+96, a+80)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto n
i:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ah
	Fn10157(m, a+416, a+288, 266656, 5596584)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = an
	Fn9870(m, l0, a+272, a+256, a+240)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
q:
	if l == 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	E = Fn10003(m, a+304)
	b = m.M
	if E == 0 {
		goto c
	}
	goto i
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4683538553546735616
	goto p
o:
	if n == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a))) = aD
	L = Fn10003(m, a)
	b = m.M
	if L == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, d, i, C, D, l, E, F, G, n, f, H int32
	var o, I, J, K, L, N, O int32
	var c, P, Q, j, g, p, R, S, q, r, T, U, V, W, X, Y int64
	var Z, s, aa, ab, ac, t, ad, ae, u, h, af, ag, ah, ai, aj, v int64
	var ak, al, am, an, ao, ap, aq int64
	var k, w, x, ar, as, y, at, au float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto e
	}
	w = float64(0)
	if base.F64_gt(k, w)|base.F64_lt(k, w) != 1 {
		goto b
	}
d:
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = au
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn10157(m, b+480, b+32, 96504, 4459416)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2576
	return
a:
	return
b:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + D
	ar = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9878(m, b+416, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 2
	Fn9120(m, b+2560, n)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	Fn9120(m, b+384, n)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = as
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if o != 0 {
		goto h
	}
	I = Fn10115(m, 536144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9394(m, b+2560, b+144, 2325768, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+368, b+112, 96504, 2325840)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = at
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9876(m, b+2560, b+96, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	if i&255 == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	C = Fn10003(m, b+272)
	a = m.M
	if C != 0 {
		goto d
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, d, i, C, D, l, E, F, G, n, f, H int32
	var o, I, J, K, L, N, O int32
	var c, P, Q, j, g, p, R, S, q, r, T, U, V, W, X, Y int64
	var Z, s, aa, ab, ac, t, ad, ae, u, h, af, ag, ah, ai, aj, v int64
	var ak, al, am, an, ao, ap, aq int64
	var k, w, x, ar, as, y, at, au float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto e
	}
	w = float64(0)
	if base.F64_gt(k, w)|base.F64_lt(k, w) != 1 {
		goto b
	}
d:
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = au
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn10157(m, b+480, b+32, 96504, 3764616)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2576
	return
a:
	return
b:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + D
	ar = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9878(m, b+416, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 2
	Fn9120(m, b+2560, n)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	Fn9120(m, b+384, n)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = as
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if o != 0 {
		goto h
	}
	I = Fn10115(m, 439552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9394(m, b+2560, b+144, 2259024, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+368, b+112, 96504, 2259096)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = at
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9876(m, b+2560, b+96, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	if i&255 == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	C = Fn10003(m, b+272)
	a = m.M
	if C != 0 {
		goto d
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, d, i, C, D, l, E, F, G, n, f, H int32
	var o, I, J, K, L, N, O int32
	var c, P, Q, j, g, p, R, S, q, r, T, U, V, W, X, Y int64
	var Z, s, aa, ab, ac, t, ad, ae, u, h, af, ag, ah, ai, aj, v int64
	var ak, al, am, an, ao, ap, aq int64
	var k, w, x, ar, as, y, at, au float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto e
	}
	w = float64(0)
	if base.F64_gt(k, w)|base.F64_lt(k, w) != 1 {
		goto b
	}
d:
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = au
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn10157(m, b+480, b+32, 96504, 4478640)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2576
	return
a:
	return
b:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + D
	ar = *(*float64)(unsafe.Add(a, uint32(l)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9878(m, b+416, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 2
	Fn9120(m, b+2560, n)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	Fn9120(m, b+384, n)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = as
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if o != 0 {
		goto h
	}
	I = Fn10115(m, 540384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9394(m, b+2560, b+144, 2331096, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+368, b+112, 96504, 2331168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = at
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9876(m, b+2560, b+96, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	if i&255 == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	C = Fn10003(m, b+272)
	a = m.M
	if C != 0 {
		goto d
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, R, p, e, f, S, g, l, T, q, r, s int32
	var U, V, t, c, h, W, i, n, X, u, v, w, Y, x, j, Z int32
	var k, o, aa, y, z, A, ab, ac, ad int32
	var d, B, C, ae, af, D, ag, ah, ai, aj, ak, al, E, F, am, an int64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, G, H, I, J int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var K, L, aM, aN, aO, aP, aQ, aR float64
	N = m.G0
	b = N - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(O-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	B = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
	Fn9906(m, b+320, b+256, b+240)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(D+-1) {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+320))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
d:
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto j
	}
	h = t
k:
	if h == 0 {
		i = t
		goto l
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
l:
	if i == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[18])))
	if int32(uint32(n)>>16) != i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	u = c + X
	v = n & 65535
	w = v << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	aP = *(*float64)(unsafe.Add(a, uint32(u+w+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aP
m:
	au = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	x = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw == 7 {
		goto n
	}
	j = x
o:
	if j == 0 {
		k = x
		goto p
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = Z
p:
	if k == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(o)>>16) != k {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	y = c + aa
	z = o & 65535
	A = z << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	aR = *(*float64)(unsafe.Add(a, uint32(y+A+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aR
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn9876(m, b+336, b+112, b+96, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	m.G0 = b + 2432
	return
a:
	return
c:
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto r
	}
	f = p
s:
	if f == 0 {
		g = p
		goto t
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = S
t:
	if g == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(l)>>16) != g {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	q = e + T
	r = l & 65535
	s = r << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	aN = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aN
u:
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn9870(m, l0, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
i:
	if D == 0 {
		goto d
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	R = Fn10003(m, b+224)
	a = m.M
	if R == 0 {
		goto d
	}
	goto c
r:
	f = base.I32_trunc_sat_f64_u(aM)
	goto s
h:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	Fn9162(m, b+288, b+208, 296184, 3471864)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
j:
	h = base.I32_trunc_sat_f64_u(aO)
	goto k
e:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn9162(m, b+288, b+144, 296224, 3471936)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
n:
	j = base.I32_trunc_sat_f64_u(aQ)
	goto o
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	Fn9162(m, b+288, b+128, 295528, 3472008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, d, J, c, e, K, L, N, f int32
	var O, P, Q, g, R, S, T, h, U, V, W, i, X, Y, Z, j int32
	var aa, ab, k, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, l, ao, n, ap, aq, o int64
	var p, ar, as, q, r, at, au, s, t, av, aw, u, v, ax, ay, w int64
	var x, az, aA, y, z, aB, aC, A int64
	var aD, aE, aF, B float64
	C = m.G0
	b = C - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn10157(m, b+416, b+272, 125312, 3595992)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if ag != 1 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah != 1 {
		goto e
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+416))
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(aD, aE) == 0 {
		goto f
	}
b:
	B = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2480
	return
c:
	return
f:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	Fn10157(m, b+400, b+224, 242760, 3596064)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	d = base.I32_wrap_i64(l)
	if d|128 != 195 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = J + base.I32_trunc_sat_f64_u(aF)
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	switch e + -22 {
	case 0:
		goto h
	case 1, 2, 3, 5, 7:
		goto a
	case 4:
		goto i
	case 6:
		goto j
	case 8:
		goto k
	default:
	}
	if e == 9 {
		goto l
	}
	if e != 16 {
		goto a
	}
	if d != 195 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = K
n:
	switch k&65535 + -86 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
a:
	B = float64(1)
	goto g
e:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	G = Fn10149(m, b+256, b+240)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if uint32(G) < 2 {
		goto b
	}
	goto f
m:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ab
	goto n
i:
	if d != 195 {
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = Y
r:
	if j != 83 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	w = 4687494321505566720
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	aa = Fn10130(m, b+144, b+128)
	a = m.M
	if aa != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = V
t:
	if i != 80 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	u = 4687375299371859968
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	X = Fn10130(m, b+112, b+96)
	a = m.M
	if X != 0 {
		goto b
	}
	goto a
j:
	if d != 195 {
		goto u
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = S
v:
	if h != 73 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	s = 4687317849889308672
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	U = Fn10130(m, b+80, b+64)
	a = m.M
	if U != 0 {
		goto b
	}
	goto a
k:
	if d != 195 {
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = P
x:
	if g != 65 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	q = 4687281291127685120
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	R = Fn10130(m, b+48, b+32)
	a = m.M
	if R != 0 {
		goto b
	}
	goto a
h:
	if d != 195 {
		goto y
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = L
z:
	if f != 65 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	o = 4687278817226522624
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	O = Fn10130(m, b+16, b)
	a = m.M
	if O != 0 {
		goto b
	}
	goto a
y:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = N
	goto z
w:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = Q
	goto x
u:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = T
	goto v
s:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = W
	goto t
q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = Z
	goto r
p:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	A = 4687433023732318208
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	ad = Fn10130(m, b+208, b+192)
	a = m.M
	if ad != 0 {
		goto b
	}
	goto a
o:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	y = 4687428900563714048
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	ac = Fn10130(m, b+176, b+160)
	a = m.M
	if ac != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, l, e, o, f, F, p, G, H, I, J, g, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, r, X, Y, Z, j, s, aa, ab, ac, k, ad, ae, af int64
	var ag, ah, ai, aj, ak, t, al, am, an, ao, u, ap, aq, ar, as, at int64
	var au, av, aw, v, w, x, ax, n, y, z, ay, az, aA, aB, aC, aD int64
	var aE, aF int64
	var aG, aH, aI, aJ, h, aK, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	e = l + l1
	aG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aG
	aH = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aH
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = l + base.I32_trunc_sat_f64_u(aI)
	F = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694472165892816896
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 724696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn9394(m, b+368, b+296, 2480496, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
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
	Fn8779(m, g, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aK))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+416, b+120, 376, 5492616)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ax = Fn9997(m, h)
	a = m.M
	n = ax
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto q
}
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var p, b, q, r, s, t, d, u, v, w, x, y, z, A, B, C int32
	var D, E int32
	var c, j, F, G, H, I, J, K, e, L, k, N, f, O, P, Q int64
	var R, g, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, l, ah, h, ai, aj, ak, al, i, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, n int64
	var o, ay, az, aA float64
	p = m.G0
	b = p - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+608)) < 131073 {
		goto c
	}
	Fn8678(m, b+608)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if s != 6 {
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	F = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
f:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	o = *(*float64)(unsafe.Add(a, uint32(d)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if u != 0 {
		goto d
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(ay) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	L = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	Fn10157(m, b+528, b+176, 509640, 4472160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	az = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	Fn10157(m, b+480, b+160, 483120, 4472232)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	O = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn9870(m, b+464, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9933(m, b+448, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2656
	return
a:
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
	Fn10157(m, b+544, b+352, 509640, 4472304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aA
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	Fn10157(m, b+496, b+336, 483128, 4472376)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	Fn9870(m, b+480, b+320, b+304, b+288)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn9924(m, b+368, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto b
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
}
func Fn3508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, d, i, e, K, n, L, N, o, O, p, g, P int32
	var Q, R, S, T, q, U, V, W, X, Y, Z, aa, r, s, t, c int32
	var u, v, ab, ac int32
	var f, w, x, y, ad, z, A, ae, af, B, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, C, as, D, at, E, F, au, av, aw, ax int64
	var h, ay, j, az, G, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, k, aL, l, aM, aN float64
	H = m.G0
	b = H - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(I-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn10114(m, l1, 1)
	a = m.M
	e = d + i
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	n = d + K
	aD = *(*float64)(unsafe.Add(a, uint32(n)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aD
	w = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = int64(*(*uint8)(unsafe.Add(a, uint32(n)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	Fn9900(m, b+400, b+224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+400))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = aE
	z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto d
	}
	Fn10056(m, i)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d + N
	aF = *(*float64)(unsafe.Add(a, uint32(o)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aF
	A = int64(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn10157(m, b+368, b+192, 132312, 4623216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = d + p
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 37
	aG = *(*float64)(unsafe.Add(a, uint32(g)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(p)
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g)+304)))
	aH = *(*float64)(unsafe.Add(a, uint32(g)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	Fn10157(m, b+272, b+176, 111736, 4623288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	aI = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aI
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = Fn10113(m, Q+7466, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R)
	ai = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	Fn9933(m, b+272, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	q = d + T
	aJ = *(*float64)(unsafe.Add(a, uint32(q)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aJ
	C = int64(*(*uint8)(unsafe.Add(a, uint32(q)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn10157(m, b+272, b+80, 111736, 4623360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(d+V)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aK = *(*float64)(unsafe.Add(a, uint32(b)+368))
	Fn3499(m, b+352, W, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	Fn10157(m, b+336, b+48, 214592, 4623432)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn10157(m, b+320, b+32, 128032, 4623504)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if h == 0 {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if h != 7 {
		j = h
		l = k
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		j = h
		l = k
		goto c
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	s = d + r
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[24]))))
	aL = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	j = ay
	l = aL
c:
	t = 5
	Fn9120(m, l0, t)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(aM)
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(az)
	u = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693384474015039488
	aN = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aN
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if v != 0 {
		goto f
	}
	ab = Fn10115(m, 616048)
	a = m.M
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(ab)
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9394(m, b+272, b+16, 2372568, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	m.G0 = b + 2464
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	goto g
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3309, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 448840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264208, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn3780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3311, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 448872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264280, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, e, F, g, G, f, c, H, k, h, I, l, J int32
	var K, L, N, O, P, Q, R, S, T, U, n, o, V, p, q, W int32
	var X int32
	var d, Y, Z, r, aa, ab, ac, s, t, ad, ae, af, ag, ah, ai, aj int64
	var ak, u, al, am, an, ao, ap, v, aq, ar, as, w, at, au, av, x int64
	var i, aw, y, z, j, ax, A, B int64
	var ay, az, aA, aB, aC, aD float64
	C = m.G0
	b = C - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	e = Fn10114(m, l1, 3)
	a = m.M
	F = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn10113(m, g+3935, F)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + f
	H = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(G)
	Fn10056(m, e)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	k = 2
	Fn9120(m, b+400, k)
	a = m.M
	ay = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = f + base.I32_trunc_sat_f64_u(ay)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(I)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if l != 0 {
		goto c
	}
	J = Fn10115(m, 473016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9394(m, b+320, b+256, 2290344, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	Fn9304(m, b+320, b+224, b+208, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn10113(m, g+3937, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(N)
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O == 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9166(m, b+416, b+176, 6328, b+160, 4299072, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn10113(m, g+3933, 0)
	a = m.M
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(Q)
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn9166(m, b+320, b+144, 473744, b+128, 4299216, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	S = Fn10113(m, g+3934, 0)
	a = m.M
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(S)
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn9166(m, b+320, b+112, 474072, b+96, 4299936, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = az
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn9166(m, b+320, b+80, 474096, b+64, 4300008, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(n)
	o = f + n
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2768)))
	aA = *(*float64)(unsafe.Add(a, uint32(o)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn9881(m, b+320, b+48, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+320))
	y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aB
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(p)
	q = f + p
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+288)))
	aC = *(*float64)(unsafe.Add(a, uint32(q)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn9881(m, b+320, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+320))
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aD
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2480
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(l)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, e, o, f, F, p, G, H, I, J, g, i int32
	var K, c, q, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, X, r, Y, Z, aa, j, s, ab, ac, ad, k, ae, af int64
	var ag, ah, ai, aj, ak, al, t, am, an, ao, ap, u, aq, ar, as, at int64
	var au, av, aw, ax, v, w, x, ay, n, y, z, az, aA, aB, aC, aD int64
	var aE, aF, aG int64
	var aH, aI, aJ, aK, aL, h, aM, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	e = l + l1
	aH = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aH
	aI = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+480, o)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = l + base.I32_trunc_sat_f64_u(aK)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694475258269270016
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if p != 0 {
		goto h
	}
	G = Fn10115(m, 725064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	Fn9394(m, b+368, b+296, 2481216, b+280)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aj
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	g = b + 320
	i = b + 152
	K = m.G0
	c = K - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	Fn8721(m, c+32, c+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn8779(m, g, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(aM))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn10157(m, b+416, b+120, 376, 5493120)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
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
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	P = Fn10003(m, b+136)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto g
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ay = Fn9997(m, h)
	a = m.M
	n = ay
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto q
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, c, H, I, J, K, L, N, O, P, Q, R int32
	var S int32
	var T, f, g, U, h, i float64
	var j, V, W, X, d, k, l, Y, Z, aa, ab, n, ac, ad, o, p int64
	var ae, af, q, ag, r, s, e, ah, ai, t, aj, ak, al, am, u, v int64
	var w, x, y, an, ao, z, A, ap, aq, B, C, ar, as int64
	D = m.G0
	b = D - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+560)) < 131073 {
		goto c
	}
	Fn8678(m, b+560)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	c = G + l1
	T = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = T
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	V = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	Fn10157(m, b+528, b+336, 6328, 2937552)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	Fn10157(m, b+512, b+320, 97528, 2937624)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	k = 4683956367965290496
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn9876(m, b+496, b+304, b+288, b+272, b+256)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(n+-1) {
		goto h
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+496))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto d
	}
e:
	U = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = U
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	Fn10157(m, b+432, b+192, 104176, 2937696)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn9870(m, b+416, b+176, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto i
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto j
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2608
	return
a:
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto k
	}
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn10004(m, l0, b+224, b+208)
	a = m.M
	goto b
h:
	if n == 0 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	K = Fn10003(m, b+240)
	a = m.M
	if K == 0 {
		goto e
	}
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
f:
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn10157(m, b+432, b+112, 368, 2937768)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	R = Fn10129(m, b+96, 536, 9)
	a = m.M
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if R == 0 {
		goto l
	}
	if w == 0 {
		goto m
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
i:
	if t == 0 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	P = Fn10003(m, b+128)
	a = m.M
	if P == 0 {
		goto g
	}
	goto f
l:
	if w == 0 {
		goto n
	}
	z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3329, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 449160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264928, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, b, G, H, k, c, d, I, e, i, J, l, n, o, K, p int32
	var f, L, g, j, N, q, r, s, O, P, Q, R, S, t, T, U int32
	var V, W, X int32
	var h, Y, Z, aa, ab, ac, ad, u, v, ae, af, ag, ah, w, x, ai int64
	var aj, ak, al, y, am, an, ao, ap, aq, ar, z, as, at, au, A, B int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var C int64
	var aL, aM, aN, aO, D, E, aP float64
	F = m.G0
	b = F - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[34])))
	if int32(uint32(i)>>16) != e {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + J
	n = i & 65535
	o = n << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	aM = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aM
j:
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	p = 0
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[35])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + N
	r = j & 65535
	s = r << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	aO = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aO
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	Fn9870(m, b+416, b+256, b+240, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(y+-1) {
		goto o
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+416))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto b
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	t = c + l1
	aP = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aP
	z = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn10157(m, b+368, b+160, 376, 3591024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	Fn8763(m, b+320, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = 4688562222174044160
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	Fn9218(m, b+352, b+128, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9924(m, b+336, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int64)(unsafe.Add(a, uint32(l0))) = C
		m.G0 = b + 2480
		return
	}
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(aL)
	goto h
e:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	Fn9162(m, b+336, b+288, 305904, 3590808)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(aN)
	goto l
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ah
	Fn9162(m, b+336, b+272, 304280, 3590880)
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
	R = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if R == 0 {
		goto p
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	Fn9166(m, b+400, b+192, 127936, b+176, 3590952, 1)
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
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	Q = Fn10003(m, b+208)
	a = m.M
	if Q == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var v, a, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P int32
	var c, Q, R, S, T, U, V, d, W, X, e, f, Y, Z, aa, ab int64
	var ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, am, an, ao, ap, h int64
	var aq, ar, i, j, as, at, au, av, aw, ax, ay, az, aA, aB, k, aC int64
	var aD, aE, aF, l int64
	var n, o, p, q, r, s, t, u float64
	v = m.G0
	a = v - 2592
	m.G0 = a
	if 33030144 <= uint32(a+544) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(w-(a+544)) < 131073 {
		goto d
	}
	Fn8678(m, a+544)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	Q = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = R
	Fn10157(m, a+528, a+352, 97880, 4555680)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = V
	Fn9881(m, a+464, a+336, a+320)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(d+-1) {
		goto j
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+464))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
f:
	ak = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	Fn10157(m, a+496, a+176, 105168, 4557120)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ap
	Fn9881(m, a+400, a+160, a+144)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(h+-1) {
		goto k
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+400))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto g
	}
h:
	aw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ax
	Fn10157(m, a+480, a+64, 104176, 4557192)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aB
	Fn9881(m, a+368, a+48, a+32)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(k+-1) {
		goto l
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+368))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
b:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 2592
	return
a:
	return
e:
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	f = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f
	Y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	Fn9900(m, a+512, a+288, a+272)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ab
	Fn10157(m, a+496, a+256, 104176, 4555752)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = af
	Fn9881(m, a+432, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(g+-1) {
		goto m
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+432))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto i
	}
	goto b
j:
	if d == 0 {
		goto f
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = X
	A = Fn10003(m, a+304)
	b = m.M
	if A == 0 {
		goto f
	}
	goto e
i:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aj
	Fn4503(m, a+416, l1, a+192)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	if g == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ah
	E = Fn10003(m, a+208)
	b = m.M
	if E == 0 {
		goto b
	}
	goto i
g:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	j = 4684898099674480640
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
	as = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = as
	at = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	Fn9900(m, a+480, a+112, a+96)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = av
	Fn4503(m, a+416, l1, a+80)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	if h == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	I = Fn10003(m, a+128)
	b = m.M
	if I == 0 {
		goto h
	}
	goto g
c:
	aE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aF
	Fn4503(m, a+416, l1, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	if k == 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	O = Fn10003(m, a+16)
	b = m.M
	if O == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3327, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 449128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264856, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3323, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 449064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264712, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3319, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 449000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264568, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, f, i, e, d, D, E, j, k, F, G, H, I int32
	var J, l, n, K, L, o, p, N, O int32
	var c, q, r, P, Q, R, S, s, T, U, V, W, X, t, u, v int64
	var Y, Z, aa, w, x, y, ab, ac, ad, g, ae, af, ag, ah, ai, aj int64
	var z, h, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB float64
	A = m.G0
	b = A - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 3
	e = Fn10114(m, l1, i)
	a = m.M
	d = f + e
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = ax
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(i) {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	ay = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ay
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	Fn10157(m, b+512, b+304, 721928, 5513784)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	Fn10157(m, b+496, b+288, 722080, 5513856)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+496))
	s = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = az
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(j)
	k = f + j
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[39]))))
	aA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	Fn10157(m, b+464, b+272, 721928, 5513928)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	Fn10157(m, b+448, b+256, 722080, 5514000)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9120(m, b+432, 2)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn10113(m, H+5935, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(I)
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	u = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn9217(m, b+384, b+240, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	n = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+n))) = l
	w = 4687784867453206528
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(n)
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	Fn9432(m, b+384, b+192, b+176, b+160)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	ae = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	Fn9876(m, b+480, b+144, b+128, b+112, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(o)
	p = f + o
	z = int64(*(*uint8)(unsafe.Add(a, uint32(p)+3168)))
	aB = *(*float64)(unsafe.Add(a, uint32(p)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn9876(m, b+384, b+80, b+64, b+48, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2576
	return
a:
	return
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto g
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, p, h, i, n, q, e, H, r, I, J, K, L int32
	var f, j, N, c, s, O, P, Q, R, S, T, U, V, W int32
	var d, X, Y, Z, t, aa, ab, ac, k, u, ad, ae, af, l, ag, ah int64
	var ai, aj, ak, al, v, am, an, ao, ap, aq, ar, w, as, at, au, av int64
	var aw, ax, ay, az, x, y, z, aA, o, A, B, aB, aC, aD, aE, aF int64
	var aG, aH, aI int64
	var aJ, aK, aL, g, aM, C, D float64
	E = m.G0
	b = E - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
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
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = h + l1
	aJ = *(*float64)(unsafe.Add(a, uint32(i)+1608))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	n = 2
	q = Fn10106(m, p, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+q))) = p
	Fn9120(m, b+480, n)
	a = m.M
	aK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = h + base.I32_trunc_sat_f64_u(aK)
	H = 18627
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(H)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4641803840935428096
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if r != 0 {
		goto h
	}
	I = Fn10115(m, 724256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(I)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	Fn9394(m, b+368, b+296, 2479848, b+280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	aL = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = al
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	f = b + 320
	j = b + 152
	N = m.G0
	c = N - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s == 6 {
		goto j
	}
	if s != 33 {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap
	Fn8721(m, c+32, c+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(w+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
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
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*float64)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(aM))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Q)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	Fn10157(m, b+416, b+120, 376, 5491608)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = v + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	y = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	o = z
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	A = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto p
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if w == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	R = Fn10003(m, b+136)
	a = m.M
	if R == 0 {
		goto f
	}
	goto e
b:
	o = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	aA = Fn9997(m, g)
	a = m.M
	o = aA
	goto g
n:
	z = 9221120237041090560
	goto o
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto q
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b, w, x, y, k, h, c, z, l, A, B, d, C, D, E int32
	var F, G, H, I, J int32
	var e, K, L, N, O, n, P, Q, R, S, T, o, U, i, j, V int64
	var p, q, f, r, s, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, g, t, u, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay int64
	var az, aA, aB, aC, aD, aE float64
	v = m.G0
	b = v - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+480)) < 131073 {
		goto b
	}
	Fn8678(m, b+480)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if y != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
c:
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	az = *(*float64)(unsafe.Add(a, uint32(l4)))
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k = 3
	Fn9120(m, b+432, k)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+432))
	c = h + base.I32_trunc_sat_f64_u(aA)
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(N)
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681763941779505152
	aB = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aB
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if l != 0 {
		goto d
	}
	A = Fn10115(m, 188272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(A)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	Fn9394(m, b+384, b+304, 2174784, b+288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	d = h + l1
	aC = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aC
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	Fn10157(m, b+384, b+272, 102264, 2803920)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	aD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Fn10157(m, b+384, b+256, 137896, 2803992)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	s = 4683978083319939072
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	W = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	Y = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn9924(m, b+384, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	aE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aE
	F = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if F != 9 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	Fn8798(m, b+384, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	t = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	Fn9924(m, b+384, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto h
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10004(m, l0, b+16, b)
	a = m.M
i:
	m.G0 = b + 2528
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(l)
	goto e
f:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn10157(m, b+384, b+144, 46304, 2804064)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	goto g
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto i
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3317, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 448968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264496, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+3313, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 448904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2264352, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn5303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, G, k, H, I, l, n, d, J, o, K int32
	var L, N, O, P, Q, p, q, c, R, S, r, T, U, f int32
	var e, V, W, s, t, g, X, Y, h, Z, aa, ab, ac, u, ad, ae int64
	var af, ag, ah, v, ai, aj, ak, al, am, w, x, an, ao, ap, aq, ar int64
	var as, at, y, au, av, aw, ax, ay int64
	var j, az, i, z, A, aA, aB, aC, aD, aE, aF float64
	B = m.G0
	b = B - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(C-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn10157(m, b+320, b+192, 214592, 4585128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	Fn10157(m, b+240, b+176, 128032, 4585200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = X
	if g == 0 {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if g != 7 {
		h = g
		i = j
		goto e
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		h = g
		i = j
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(l1)
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	k = G + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
	az = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	h = Y
	i = az
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn5301(m, b+288, l1, b+160, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(u+-1) {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+288))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn10157(m, b+240, b+112, 596928, 4585272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn10157(m, b+240, b+96, 111736, 4585344)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	an = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn10157(m, b+272, b+80, 214592, 4585416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn10157(m, b+240, b+64, 97528, 4585488)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+240))
	as = *(*int64)(unsafe.Add(a, uint32(b)+248))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+288))
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	p = 6
	Fn9120(m, b+256, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+256))
	c = q + base.I32_trunc_sat_f64_u(aF)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(an)
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681508855081861120
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aD
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = aE
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	if r != 0 {
		goto i
	}
	T = Fn10115(m, 606320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(T)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	Fn9394(m, b+240, b+48, 2361408, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = b + 256
c:
	ax = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 2400
	return
a:
	return
b:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	l = 3
	Fn9120(m, b+304, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+304))
	d = n + base.I32_trunc_sat_f64_u(aA)
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693352519458357248
	aB = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aB
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if o != 0 {
		goto j
	}
	K = Fn10115(m, 606280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(K)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9394(m, b+240, b+16, 2361336, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = b + 304
	goto c
g:
	if u == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	I = Fn10003(m, b+128)
	a = m.M
	if I != 0 {
		goto h
	}
	goto b
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	f = b + 304
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	f = b + 256
	goto c
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, a, C, D, E, c, F, G, H, g, I, J, K, h, e, L int32
	var j, N, O, P, Q, k, R int32
	var f, l, S, n, o, T, U, V, W, p, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, q, r, i, d, aj, s, ak, al, am, an int64
	var ao, ap, aq, ar, t, u, as, at int64
	var au, av, aw, v, w, x, ax, ay, y, z, az, A, aA float64
	B = m.G0
	a = B - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(C-(a+480)) < 131073 {
		goto c
	}
	Fn8678(m, a+480)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	E = *(*int32)(unsafe.Add(b, _consts[0]))
	c = E + l1
	au = *(*float64)(unsafe.Add(b, uint32(c)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+576)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = S
	Fn10157(m, a+416, a+272, 569672, 4489656)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(l1)
	av = *(*float64)(unsafe.Add(b, uint32(a)+416))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = av
	n = *(*int64)(unsafe.Add(b, uint32(a)+424))
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+480)))
	aw = *(*float64)(unsafe.Add(b, uint32(c)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = n
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	U = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o
	W = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	Fn9870(m, a+368, a+256, a+240, a+224)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(p+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+368))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
e:
	y = *(*float64)(unsafe.Add(b, uint32(c)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = y
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+464)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = base.I64_extend_i32_u(h) & 255
	z = *(*float64)(unsafe.Add(b, uint32(c)+424))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	if i&127 != 67 {
		goto h
	}
	e = -32
i:
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[47])))
	if L != base.I32_trunc_sat_f64_u(z) {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[48]))) = 0
j:
	j = e + 4
	if j != 0 {
		e = j
		goto i
	}
h:
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	aj = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	Fn9068(m, a+432, a+128, a+112, a+96)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h&255 == 4 {
		goto k
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if s&4294967295 != 4 {
		goto l
	}
k:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	Fn9070(m, a+416, 2, a+48, a+32)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	u = 4693146704625532928
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	as = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = at
	Fn5923(m, l0, l1, a+16, a)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	m.G0 = a + 2528
	return
a:
	return
d:
	x = *(*float64)(unsafe.Add(b, uint32(c)+424))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = x
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = base.I64_extend_i32_u(g)
	Fn5922(m, a+384, l1)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g&127 != 67 {
		goto o
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if Z&4294967167 != 67 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ad
	Fn10122(m, a+352, a+160, a+144)
	b = m.M
p:
	ay = *(*float64)(unsafe.Add(b, uint32(a)+352))
	q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*uint8)(unsafe.Add(b, uint32(c)+432)) = uint8(q)
	*(*float64)(unsafe.Add(b, uint32(c)+424)) = ay
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	b = m.M
f:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	goto n
g:
	if p == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	H = Fn10003(m, a+208)
	b = m.M
	if H == 0 {
		goto e
	}
	goto d
b:
	af = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ai
	Fn9559(m, a+352, a+192, a+176)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
o:
	if g != 1 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if ae != 1 {
		goto b
	}
	J = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+432)) = uint8(J)
	ax = *(*float64)(unsafe.Add(b, uint32(a)+384))
	*(*float64)(unsafe.Add(b, uint32(c)+424)) = base.F64_add(x, ax)
	goto f
l:
	if h&255 == 1 {
		A = y
		goto q
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ap
	Fn9067(m, a+352, a+80)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+352))
	A = az
q:
	if s == 1 {
		k = a + 432
		goto r
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ar
	Fn9067(m, a+304, a+64)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = a + 304
r:
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 1
	aA = *(*float64)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_mul(A, aA)
	goto m
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var B, a, C, D, E, c, F, G, H, g, I, J, K, h, e, L int32
	var j, N, O, P, Q, k, R int32
	var f, l, S, n, o, T, U, V, W, p, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, q, r, i, d, aj, s, ak, al, am, an int64
	var ao, ap, aq, ar, t, u, as, at int64
	var au, av, aw, v, w, x, ax, ay, y, z, az, A, aA float64
	B = m.G0
	a = B - 2528
	m.G0 = a
	if 33030144 <= uint32(a+480) {
		goto c
	}
	C = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(C-(a+480)) < 131073 {
		goto c
	}
	Fn8678(m, a+480)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = f
	E = *(*int32)(unsafe.Add(b, _consts[0]))
	c = E + l1
	au = *(*float64)(unsafe.Add(b, uint32(c)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+576)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = S
	Fn10157(m, a+416, a+272, 569688, 4489800)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = base.F64_convert_i32_u(l1)
	av = *(*float64)(unsafe.Add(b, uint32(a)+416))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = av
	n = *(*int64)(unsafe.Add(b, uint32(a)+424))
	o = int64(*(*uint8)(unsafe.Add(b, uint32(c)+480)))
	aw = *(*float64)(unsafe.Add(b, uint32(c)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = n
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	U = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o
	W = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	Fn9870(m, a+368, a+256, a+240, a+224)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+376))
	if 1 < uint64(p+-1) {
		goto g
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+368))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
e:
	y = *(*float64)(unsafe.Add(b, uint32(c)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = y
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+464)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = base.I64_extend_i32_u(h) & 255
	z = *(*float64)(unsafe.Add(b, uint32(c)+424))
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	if i&127 != 67 {
		goto h
	}
	e = -32
i:
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[47])))
	if L != base.I32_trunc_sat_f64_u(z) {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[48]))) = 0
j:
	j = e + 4
	if j != 0 {
		e = j
		goto i
	}
h:
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	aj = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aj
	Fn9068(m, a+432, a+128, a+112, a+96)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h&255 == 4 {
		goto k
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if s&4294967295 != 4 {
		goto l
	}
k:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = an
	Fn9070(m, a+416, 2, a+48, a+32)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = t
	u = 4693146704625532928
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	as = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = at
	Fn5923(m, l0, l1, a+16, a)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	m.G0 = a + 2528
	return
a:
	return
d:
	x = *(*float64)(unsafe.Add(b, uint32(c)+424))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = x
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+432)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = base.I64_extend_i32_u(g)
	Fn5922(m, a+384, l1)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g&127 != 67 {
		goto o
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if Z&4294967167 != 67 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ad
	Fn10122(m, a+352, a+160, a+144)
	b = m.M
p:
	ay = *(*float64)(unsafe.Add(b, uint32(a)+352))
	q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*uint8)(unsafe.Add(b, uint32(c)+432)) = uint8(q)
	*(*float64)(unsafe.Add(b, uint32(c)+424)) = ay
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, l1)
	b = m.M
f:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	goto n
g:
	if p == 0 {
		goto e
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	H = Fn10003(m, a+208)
	b = m.M
	if H == 0 {
		goto e
	}
	goto d
b:
	af = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ai
	Fn9559(m, a+352, a+192, a+176)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
o:
	if g != 1 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if ae != 1 {
		goto b
	}
	J = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+432)) = uint8(J)
	ax = *(*float64)(unsafe.Add(b, uint32(a)+384))
	*(*float64)(unsafe.Add(b, uint32(c)+424)) = base.F64_add(x, ax)
	goto f
l:
	if h&255 == 1 {
		A = y
		goto q
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ap
	Fn9067(m, a+352, a+80)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+352))
	A = az
q:
	if s == 1 {
		k = a + 432
		goto r
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ar
	Fn9067(m, a+304, a+64)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = a + 304
r:
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = 1
	aA = *(*float64)(unsafe.Add(b, uint32(k)))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_mul(A, aA)
	goto m
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+755, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 196688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2182992, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, e, d, i, C, D, l, E, F, G, n, f, H int32
	var o, I, J, K, L, N, O int32
	var c, P, Q, j, g, p, R, S, q, r, T, U, V, W, X, Y int64
	var Z, s, aa, ab, ac, t, ad, ae, u, h, af, ag, ah, ai, aj, v int64
	var ak, al, am, an, ao, ap, aq int64
	var k, w, x, ar, as, y, at, au float64
	z = m.G0
	b = z - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto e
	}
	w = float64(0)
	if base.F64_gt(k, w)|base.F64_lt(k, w) != 1 {
		goto b
	}
d:
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = au
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn10157(m, b+480, b+32, 96504, 3755256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn10004(m, l0, b+16, b)
	a = m.M
g:
	m.G0 = b + 2576
	return
a:
	return
b:
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + D
	ar = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	S = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	Fn9870(m, b+432, b+256, b+240, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9878(m, b+416, b+208, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 2
	Fn9120(m, b+2560, n)
	a = m.M
	as = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	Fn9120(m, b+384, n)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+384))
	f = e + base.I32_trunc_sat_f64_u(y)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = as
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if o != 0 {
		goto h
	}
	I = Fn10115(m, 437560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(I)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9394(m, b+2560, b+144, 2257656, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = y
	t = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn10157(m, b+368, b+112, 96504, 2257728)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = at
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	ah = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9876(m, b+2560, b+96, b+80, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	if i&255 == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	C = Fn10003(m, b+272)
	a = m.M
	if C != 0 {
		goto d
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto g
}
func Fn7310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, B, e, C, d, D, E, f, F, g, G, H int32
	var I, J, h, K, L, N, i, O, P, j, Q int32
	var c, k, R, S, T, U, V, W, X, Y, l, Z, aa, ab, ac, ad int64
	var n, ae, af, ag, ah, ai, aj, ak, o, al, am, an, ao, p, ap, aq int64
	var ar, as, at, au, av, q, r, aw, ax, ay, az, s, aA, aB, aC, aD int64
	var aE int64
	var t, u, aF, aG, aH, v, w, aI, aJ, aK, aL float64
	x = m.G0
	b = x - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(k+-1) {
		goto i
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == 81 {
		goto j
	}
	if e != 72 {
		goto k
	}
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aF))+12))
	if D == C {
		goto l
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	Fn10157(m, b+368, b+144, 435952, 3763176)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = d + l1
	aG = *(*float64)(unsafe.Add(a, uint32(f)+440))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(f)+448)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aG
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn9870(m, b+384, b+128, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
g:
	m.G0 = b + 2448
	return
a:
	return
b:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn9880(m, b+336, b+288)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l2))) = W
	goto f
i:
	if k == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	A = Fn10003(m, b+304)
	a = m.M
	if A != 0 {
		goto f
	}
	goto b
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto g
c:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	j = P + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	aL = *(*float64)(unsafe.Add(a, uint32(j)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aL
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	Fn9055(m, b+384, b+176, b+160)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
k:
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn10157(m, b+336, b+48, 435952, 6216720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aJ
	q = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	i = N + l1
	aK = *(*float64)(unsafe.Add(a, uint32(i)+440))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+448)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aK
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
j:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	Fn8778(m, b+320, b+272)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(o+-1) {
		goto n
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+320))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) == 1 {
		goto d
	}
	goto c
l:
	g = d + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(g)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	aH = *(*float64)(unsafe.Add(a, uint32(g)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aH
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn8739(m, b+384, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
d:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn10157(m, b+368, b+240, 435952, 3763248)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	h = J + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+440))
	p = int64(*(*uint8)(unsafe.Add(a, uint32(h)+448)))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aI
	aq = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn9870(m, b+384, b+224, b+208, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
n:
	if o == 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	H = Fn10003(m, b+256)
	a = m.M
	if H == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, p, F, G, H, I, f, i, J int32
	var c, q, K, L, N, O, P, Q, R, S, T int32
	var d, U, V, W, r, X, Y, Z, j, s, aa, ab, ac, k, ad, ae int64
	var af, ag, ah, ai, t, aj, ak, al, am, an, ao, u, ap, aq, ar, as int64
	var at, au, av, aw, v, w, x, ax, n, y, z, ay, az, aA, aB, aC int64
	var aD, aE, aF int64
	var aG, aH, aI, g, aJ, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aG = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	o = 4
	Fn9120(m, b+480, o)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 46384067
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694448595112296448
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 721952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn9394(m, b+368, b+296, 2476608, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	f = b + 320
	i = b + 152
	J = m.G0
	c = J - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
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
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aJ))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(N)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+416, b+120, 376, 5485200)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	O = Fn10003(m, b+136)
	a = m.M
	if O == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ax = Fn9997(m, g)
	a = m.M
	n = ax
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto q
}
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, E, F, g, e, h, G, H, I, J, K int32
	var L, N, i, O, P int32
	var c, j, Q, R, S, T, k, U, V, l, W, X, Y, Z, aa, ab int64
	var ac, ad, n, ae, af, d, ag, ah, o, ai, aj, ak, al, p, q, r int64
	var s, am, an, ao, ap, aq, ar, as, t int64
	var at, u, v, f, w, x, y, au, av float64
	z = m.G0
	b = z - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+432)) < 131073 {
		goto e
	}
	Fn8678(m, b+432)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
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
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j == c {
		goto f
	}
	if j != 7 {
		goto j
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(at) == 0 {
		goto f
	}
j:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	Fn10157(m, b+416, b+240, 3152, 4336584)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn10157(m, b+400, b+224, 5512, 4336656)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(k+-1) {
		goto k
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+400))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto d
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(n+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+400))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto g
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn8818(m, b+2480, b+112, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = au
	if o&4294967167 != 67 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
i:
	p = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4692054545981767680
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4692055233176535040
	Fn10143(m, b+384, 3, b+256)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	i = N + l1
	av = *(*float64)(unsafe.Add(a, uint32(i)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = av
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn7980(m, b+352, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn7991(m, b, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2496
	return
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
d:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	g = F + l1
	f = *(*float64)(unsafe.Add(a, uint32(g)+72))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = f
	w = *(*float64)(unsafe.Add(a, uint32(b)+416))
	l = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if l != 1 {
		goto o
	}
	if e != 1 {
		goto b
	}
	if base.F64_eq(w, f) != 0 {
		goto c
	}
	goto b
k:
	if k == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	E = Fn10003(m, b+208)
	a = m.M
	if E != 0 {
		goto b
	}
	goto d
o:
	h = base.I32_wrap_i64(l)
	if h&-129 != 67 {
		goto p
	}
	if e&127 == 67 {
		goto q
	}
p:
	if h != e {
		goto b
	}
	if e != 4 {
		goto r
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	G = Fn10146(m, b+192, b+176)
	a = m.M
	if G == 0 {
		goto c
	}
	goto b
r:
	if base.I32_trunc_sat_f64_u(w) == base.I32_trunc_sat_f64_u(f) {
		goto c
	}
	goto b
q:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	H = Fn10130(m, b+160, b+144)
	a = m.M
	if H == 0 {
		goto b
	}
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4692053034153279488
	goto n
l:
	if n == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	I = Fn10003(m, b+128)
	a = m.M
	if I == 0 {
		goto h
	}
	goto g
m:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn9072(m, b+304, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, p, F, G, H, I, f, i, J int32
	var c, q, K, L, N, O, P, Q, R, S, T int32
	var d, U, V, W, r, X, Y, Z, j, s, aa, ab, ac, k, ad, ae int64
	var af, ag, ah, ai, t, aj, ak, al, am, an, ao, u, ap, aq, ar, as int64
	var at, au, av, aw, v, w, x, ax, n, y, z, ay, az, aA, aB, aC int64
	var aD, aE, aF int64
	var aG, aH, aI, g, aJ, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aG = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	o = 4
	Fn9120(m, b+480, o)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 46384067
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694449144868110336
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 722016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn9394(m, b+368, b+296, 2476680, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	f = b + 320
	i = b + 152
	J = m.G0
	c = J - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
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
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aJ))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(N)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+416, b+120, 376, 5485272)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	O = Fn10003(m, b+136)
	a = m.M
	if O == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ax = Fn9997(m, g)
	a = m.M
	n = ax
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto q
}
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, c, g, d, F, G, H, I, i, J, K, j, L int32
	var N, k, O, l, h, P, Q, R, n, S, T, o, e, U, p, V int32
	var W, X, Y, Z int32
	var f, q, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, t, aj, ak int64
	var al, u, am, an, ao, v, w, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, x, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, aL int64
	var aM, z int64
	var aN, aO, aP, aQ, aR, A, B, aS, aT float64
	C = m.G0
	b = C - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+400)) < 131073 {
		goto e
	}
	Fn8678(m, b+400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 1)
	a = m.M
	d = c + g
	aN = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, g)
	a = m.M
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	F = Fn10129(m, b+256, 6328, 7)
	a = m.M
	if F != 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	G = Fn10129(m, b+240, 96784, 10)
	a = m.M
	if G == 0 {
		goto h
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
c:
	m.G0 = b + 2448
	return
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	i = c + I
	aO = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aO
	s = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	Fn8774(m, b+368, b+224, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if base.F64_eq(aP, float64(0)) != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	j = c + K
	aQ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+352, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	k = c + N
	aR = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aR
	u = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ao
	Fn9878(m, b+304, b+160, b+144)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+352))
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if w != 1 {
		goto j
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(A, B) != 0 {
		goto d
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	n = c + R
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn10113(m, S+753, g)
	a = m.M
	o = 2
	Fn9120(m, b+288, o)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aT = *(*float64)(unsafe.Add(a, uint32(b)+352))
	e = c + base.I32_trunc_sat_f64_u(aT)
	U = 1538
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(T)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if p != 0 {
		goto k
	}
	V = Fn10115(m, 196656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(V)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	Fn9394(m, b+288, b+64, 2182920, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn9304(m, b+288, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		goto m
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto c
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto c
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto c
j:
	l = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto o
	}
	if l&-129 == 67 {
		goto p
	}
o:
	if h != l {
		goto b
	}
	if h != 4 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	P = Fn10146(m, b+128, b+112)
	a = m.M
	if P == 0 {
		goto d
	}
	goto b
q:
	if base.I32_trunc_sat_f64_u(A) == base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto b
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	Q = Fn10130(m, b+96, b+80)
	a = m.M
	if Q == 0 {
		goto b
	}
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto l
m:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto c
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto c
}
func Fn8191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var v, a, w, x, y, f, z, A, B, C, D, E, d, F, G, e int32
	var H, I int32
	var c, g, J, K, h, L, N, i, j, O, P, Q, R, S, T, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, k, l, ai int64
	var aj, ak, al, am, an, n, o, ao, ap, p, q, aq, ar, as, at, au int64
	var av, r, aw, ax, s int64
	var ay, t, u, az, aA float64
	v = m.G0
	a = v - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(w-(a+512)) < 131073 {
		goto d
	}
	Fn8678(m, a+512)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	f = y + l1
	ay = *(*float64)(unsafe.Add(b, uint32(f)+40))
	g = int64(*(*uint8)(unsafe.Add(b, uint32(f)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = ay
	if g != 6 {
		goto g
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = K
	Fn8778(m, a+400, a+240)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+408))
	if 1 < uint64(h+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+400))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto e
	}
f:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = af
	Fn9881(m, a+464, a+144, a+128)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ah
j:
	d = *(*int32)(unsafe.Add(b, uint32(a)+488))
	if d < 6 {
		goto b
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+480))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(az) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = l
	ai = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	Fn9293(m, a+384, a+112, a+96)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = al
k:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = n
	o = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = n
	ao = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ap
	Fn9233(m, a+448, a+80, a+64)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+456))
	if e < 6 {
		goto c
	}
	aA = *(*float64)(unsafe.Add(b, uint32(a)+448))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aA) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	p = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = q
	aq = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = q
	Fn9293(m, a+384, a+48, a+32)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = at
l:
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = r
	aw = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ax
	s = 4672774884466622464
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = s
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = r
	Fn9233(m, l0, a+16, a)
	b = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = a + 2560
		return
	}
a:
	return
g:
	U = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = V
	Fn10157(m, a+416, a+304, 96720, 6258912)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ab
	Fn9870(m, a+480, a+288, a+272, a+256)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
e:
	i = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	Fn10157(m, a+432, a+208, 96720, 4536456)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = T
	Fn9870(m, a+464, a+192, a+176, a+160)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
h:
	if h == 0 {
		goto f
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	z = Fn10003(m, a+224)
	b = m.M
	if z == 0 {
		goto f
	}
	goto e
b:
	am = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = an
	goto k
c:
	au = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = av
	goto l
}
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, F, G, p, H, I, J, K, f int32
	var i, L, c, q, N, O, P, Q, R, S, T, U, V int32
	var d, W, X, Y, r, Z, aa, ab, j, s, ac, ad, ae, k, af, ag int64
	var ah, ai, aj, ak, t, al, am, an, ao, ap, aq, u, ar, as, at, au int64
	var av, aw, ax, ay, v, w, x, az, n, y, z, aA, aB, aC, aD, aE int64
	var aF, aG, aH int64
	var aI, aJ, aK, g, aL, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aI
	o = 3
	Fn9120(m, b+480, o)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aJ)
	F = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	G = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694452031086133248
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	if p != 0 {
		goto h
	}
	H = Fn10115(m, 732152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(H)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn9394(m, b+368, b+296, 2486760, b+280)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	aK = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aK
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	af = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	f = b + 320
	i = b + 152
	L = m.G0
	c = L - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
	Fn8721(m, c+32, c+16)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(aL))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(P)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn10157(m, b+416, b+120, 376, 5505576)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto p
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	Q = Fn10003(m, b+136)
	a = m.M
	if Q == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	az = Fn9997(m, g)
	a = m.M
	n = az
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto q
}
func Fn8410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, b, E, F, G, H, c, f, I, g, j, J, o, p, q, K int32
	var L, N, r, h, O, i, k, P, s, t, u, Q, R, S, d, v int32
	var T, U, V, W int32
	var e, w, X, Y, Z, aa, l, n, ab, ac, ad, ae, x, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, y int64
	var ax, ay, az, z, A, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL int64
	var aM, aN, aO, B, C, aP, aQ, aR float64
	D = m.G0
	b = D - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if w != e {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	d = G
b:
	v = d + l1
	aR = *(*float64)(unsafe.Add(a, uint32(v)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aR
	y = int64(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn10157(m, b+400, b+128, 376, 2968656)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn8763(m, b+336, b+112)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	A = 4687669693610196992
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	Fn9218(m, b+384, b+96, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	m.G0 = b + 2480
	return
a:
	return
g:
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 7 {
		goto i
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		d = c
		goto b
	}
i:
	aN = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X == 7 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		g = H
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
l:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[55])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	o = c + J
	p = j & 65535
	q = p << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	aO = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aO
m:
	l = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	Fn9870(m, b+352, b+288, b+272, b+256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(x+-1) {
		goto n
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+352))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		d = c
		goto b
	}
o:
	r = 0
	aP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ah == 7 {
		goto p
	}
	h = r
q:
	if h == 0 {
		i = r
		goto r
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = O
r:
	if i == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[56])))
	if int32(uint32(k)>>16) != i {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	s = c + P
	t = k & 65535
	u = t << 3
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	aQ = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aQ
f:
	al = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn10157(m, b+384, b+208, 3152, 2968584)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
j:
	f = base.I32_trunc_sat_f64_u(aN)
	goto k
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	Fn9162(m, b+368, b+304, 106240, 2968440)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
n:
	if x == 0 {
		d = c
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	N = Fn10003(m, b+240)
	a = m.M
	if N == 0 {
		d = c
		goto b
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(aP)
	goto q
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	Fn9162(m, b+368, b+224, 245336, 2968512)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, p, F, G, H, I, f, i, J int32
	var c, q, K, L, N, O, P, Q, R, S, T int32
	var d, U, V, W, r, X, Y, Z, j, s, aa, ab, ac, k, ad, ae int64
	var af, ag, ah, ai, t, aj, ak, al, am, an, ao, u, ap, aq, ar, as int64
	var at, au, av, aw, v, w, x, ax, n, y, z, ay, az, aA, aB, aC int64
	var aD, aE, aF int64
	var aG, aH, aI, g, aJ, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aG = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	o = 4
	Fn9120(m, b+480, o)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 46384067
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694496080270721024
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 727472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn9394(m, b+368, b+296, 2485392, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	f = b + 320
	i = b + 152
	J = m.G0
	c = J - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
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
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aJ))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(N)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+416, b+120, 376, 5502408)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	O = Fn10003(m, b+136)
	a = m.M
	if O == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ax = Fn9997(m, g)
	a = m.M
	n = ax
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto q
}
func Fn8637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, b, D, E, l, h, o, e, p, F, G, H, I, f, i, J int32
	var c, q, K, L, N, O, P, Q, R, S, T int32
	var d, U, V, W, r, X, Y, Z, j, s, aa, ab, ac, k, ad, ae int64
	var af, ag, ah, ai, t, aj, ak, al, am, an, ao, u, ap, aq, ar, as int64
	var at, au, av, aw, v, w, x, ax, n, y, z, ay, az, aA, aB, aC int64
	var aD, aE, aF int64
	var aG, aH, aI, g, aJ, A, B float64
	C = m.G0
	b = C - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+528)) < 131073 {
		goto c
	}
	Fn8678(m, b+528)
	a = m.M
	E = m.ExcPending
	if E != 0 {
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
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = V
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	h = l + l1
	aG = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	o = 4
	Fn9120(m, b+480, o)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = l + base.I32_trunc_sat_f64_u(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 46384067
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694453680353574912
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 722544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(F)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	X = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn9394(m, b+368, b+296, 2477328, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	Fn9870(m, b+448, b+264, b+248, b+232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ad = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+376))
	g = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	f = b + 320
	i = b + 152
	J = m.G0
	c = J - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto j
	}
	if q != 33 {
		goto k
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
	u = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(u+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+320))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aJ))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(N)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+432, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+416, b+120, 376, 5486856)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = t + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	w = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(w) {
		goto n
	}
	x = w
o:
	n = x
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn9895(m, b+400, b+72, b+56, b+40, 1, b+312)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto p
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2576
	return
l:
	if u == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	O = Fn10003(m, b+136)
	a = m.M
	if O == 0 {
		goto f
	}
	goto e
b:
	n = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	ax = Fn9997(m, g)
	a = m.M
	n = ax
	goto g
n:
	x = 9221120237041090560
	goto o
p:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto q
}
func Fn9214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bC, b, c, P, aV, aW, bD, aX, Q, bE, R, S, aY, z, aZ, a0 int32
	var A, ao, bF, ap, aq, bG, a1, f, T, U, V, ar, bH, a2, a3, a4 int32
	var bI, g, B, bJ, bK, bL, as, bM, W, at, h, bN, bO, bP, bQ, bR int32
	var au, bS, bT, bU, bV, a5, X, av, i, bW, bX, bY, bZ, b0, j, C int32
	var b1, b2, b3, aw, b4, Y, ax, k, b5, b6, b7, b8, b9, ay, ca, cb int32
	var cc, cd, D, a6, Z, aa, a7, a8, l, az, a9, ab, E, ce, cf, cg int32
	var ba, bb, ac, aA, aB, d, bc, bd, be, ch, n, F, ci, cj, ck, aC int32
	var cl, ad, aD, o, cm, cn, co, cp, cq, aE, cr, cs, ct, cu, bf, ae int32
	var aF, p, cv, cw, cx, cy, cz, q, G, cA, cB, cC, aG, cD, af, aH int32
	var r, cE, cF, cG, cH, cI, aI, cJ, cK, cL, cM, H, bg, I, aJ, bh int32
	var aK, aL, bi, cN, bj, bk, cO, s, ag, bl, bm, bn, cP, t, J, cQ int32
	var cR, cS, aM, cT, ah, aN, u, cU, cV, cW, cX, cY, aO, cZ, c0, c1 int32
	var c2, bo, ai, aP, v, c3, c4, c5, c6, c7, w, K, c8, c9, da, aQ int32
	var db, aj, aR, x, dc, dd, de, df, dg, aS, dh, di, dj, dk, L, bp int32
	var ak, al, bq, br, N, aT, bs, bt, bu, aU int32
	var dl, am, dm, an, e, dn, y, O float64
	var do, dp, dq, dr, ds, bv, dt, du, dv, dw, bw, dx, dy, bx, dz, dA int64
	var dB, dC, dD, by, dE, dF, dG, dH, bz, dI, dJ, dK, dL, bA, dM, dN int64
	var dO, dP, bB, dQ, dR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bS, bV, b2, ca, cd, cj, cr, cu, cB, cJ, cM, cR, cZ, c2, c9
	_, _ = dh, dk
	bC = m.G0
	b = bC - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = c + base.I32_trunc_sat_f64_u(dl)
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if aV != -1 {
		f = aV
		goto A
	}
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	aW = b + 32
	am = float64(0)
	bD = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*float64)(unsafe.Add(a, uint32(aW)))
	Q = aX + base.I32_trunc_sat_f64_u(dm)
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aX+(bE-R)+-4)))
	if S < bD {
		e = am
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if -1 < aY {
		aq = aY
		goto p
	}
	dq = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	z = base.I32_wrap_i64(dq)
	if 83 <= z {
		goto B
	}
	A = 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if -1 < ao {
		goto C
	}
	if S < R {
		e = am
		goto a
	}
	an = base.F64_floor(base.F64_div(base.F64_convert_i32_s(S-R), base.F64_convert_i32_u(A)))
	if base.F64_gt(an, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(an, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ap = base.I32_trunc_sat_f64_s(an)
D:
	if ap < 0 {
		e = am
		goto a
	}
	aq = ap
p:
	e = base.F64_convert_i32_u(aq)
a:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	a1 = base.I32_trunc_sat_f64_s(e)
E:
	f = a1
A:
	T = c + l0
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = V + f
	bH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ar <= bH {
		l = l0
		goto f
	}
	a2 = ar << 1
	a3 = a2 << (uint(U) % 32)
	a4 = int32(int64(a3) + int64(int32(12)))
	if uint32(a4) < 8193 {
		goto F
	}
	bI = m.G0
	g = bI - 32
	m.G0 = g
	B = a4
s:
	bJ = *(*int32)(unsafe.Add(a, _consts[59]))
	if bJ != 0 {
		goto G
	}
	Fn10023(m)
	a = m.M
	goto s
B:
	if !(85 <= uint32(z)) {
		A = 2
		goto e
	}
	if !(87 <= uint32(z)) {
		A = 4
		goto e
	}
	if z == 90 {
		goto H
	}
	aZ = 8
I:
	if z == 89 {
		goto J
	}
	a0 = aZ
K:
	A = a0
	goto e
H:
	aZ = 4
	goto I
J:
	a0 = 2
	goto K
q:
	bF = Fn10005(m, an)
	a = m.M
	ap = bF
	goto D
C:
	if ao*A+R <= S {
		aq = ao
		goto p
	}
	e = am
	goto a
r:
	bG = Fn10005(m, e)
	a = m.M
	a1 = bG
	goto E
f:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto L
	}
	if U == 0 {
		goto M
	}
L:
	if f < 1 {
		aU = l
		goto g
	}
	a9 = c + 12
	ab = l
	E = 0
N:
	if az != 195 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if ce <= E {
		O = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(P+E)+4)))
	y = base.F64_convert_i32_u(cf)
P:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		O = y
		goto h
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		O = y
		goto h
	}
	ac = base.I32_trunc_sat_f64_s(y)
Q:
	aA = c + ab
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if ac < 256 {
		goto t
	}
	if bc != 0 {
		goto t
	}
	bd = aB << 1
	be = bd + 12
	if uint32(be) < 8193 {
		goto R
	}
	ch = m.G0
	n = ch - 32
	m.G0 = n
	F = be
u:
	ci = *(*int32)(unsafe.Add(a, _consts[59]))
	if ci != 0 {
		goto S
	}
	Fn10023(m)
	a = m.M
	goto u
b:
	a6 = 2147483647
	if uint32(D) < uint32(a6) {
		goto T
	}
	Z = a6
U:
	aa = c + Z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aa))) = V
	a7 = V << (uint(U&31) % 32)
	if a7 == 0 {
		l = Z
		goto f
	}
	a8 = 12
	base.MemoryCopy(m, aa+a8, T+a8, a7)
	l = Z
	goto f
F:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(a3)+int64(int32(19))))>>3))+uint32(_consts[60]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[61]))))
	av = a5 * 12
	i = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[62])))
	bW = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[63])))
	if uint32(bW) <= uint32(i) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[62]))) = i + X
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[64]))
	bZ = 254
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(i)>>4)))) = uint8(bZ)
	if X == bX {
		D = i
		goto b
	}
	base.MemoryFill(m, c+i, int32(0), X)
	D = i
	goto b
W:
	D = au
	goto b
X:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	du = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(du) >> 20)
	bU = *(*int32)(unsafe.Add(a, _consts[67]))
	bV = Fn9991(m, bU, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = g + 32
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[62]))) = h + W
	bO = *(*int32)(unsafe.Add(a, _consts[64]))
	bP = -2
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(h)>>4)))) = uint8(bP)
	if W == 0 {
		au = h
		goto i
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, bR+h, bQ, W)
	au = h
	goto i
G:
	bK = 0
	dr = *(*int64)(unsafe.Add(a, _consts[68]))
	ds = *(*int64)(unsafe.Add(a, _consts[69]))
	bv = dr + ds
	dt = Fn10050(m)
	a = m.M
	if bv < dt {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bv)
	a = m.M
Z:
	if !(uint32(B) < 8193) {
		bL = Fn10052(m, B, 0)
		a = m.M
		au = bL
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[60]))))
	bM = Fn10048(m, as)
	a = m.M
	if bM == 0 {
		goto X
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[61]))))
	at = as * 12
	h = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[62])))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	if uint32(bN) <= uint32(h) {
		B = W
		goto s
	}
	goto Y
V:
	b0 = m.G0
	j = b0 - 32
	m.G0 = j
	C = X
v:
	b1 = *(*int32)(unsafe.Add(a, _consts[59]))
	if b1 != 0 {
		goto aa
	}
	Fn10023(m)
	a = m.M
	goto v
ab:
	D = ay
	goto b
ac:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cb
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	dy = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dy) >> 20)
	cc = *(*int32)(unsafe.Add(a, _consts[67]))
	cd = Fn9991(m, cc, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = j + 32
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[62]))) = k + Y
	b6 = *(*int32)(unsafe.Add(a, _consts[64]))
	b7 = -2
	*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(k)>>4)))) = uint8(b7)
	if Y == 0 {
		ay = k
		goto j
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, b9+k, b8, Y)
	ay = k
	goto j
aa:
	b2 = 0
	dv = *(*int64)(unsafe.Add(a, _consts[68]))
	dw = *(*int64)(unsafe.Add(a, _consts[69]))
	bw = dv + dw
	dx = Fn10050(m)
	a = m.M
	if bw < dx {
		goto ae
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bw)
	a = m.M
ae:
	if !(uint32(C) < 8193) {
		b3 = Fn10052(m, C, 0)
		a = m.M
		ay = b3
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[60]))))
	b4 = Fn10048(m, aw)
	a = m.M
	if b4 == 0 {
		goto ac
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[61]))))
	ax = aw * 12
	k = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[62])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	if uint32(b5) <= uint32(k) {
		C = Y
		goto v
	}
	goto ad
T:
	Z = D
	goto U
g:
	m.G0 = b + 80
	return aU
M:
	bu = c + l
	if f == 0 {
		goto af
	}
	base.MemoryCopy(m, bu+V+12, P+4, f)
af:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	aU = l
	goto g
k:
	if aB <= d {
		goto ag
	}
	N = ag
w:
	aT = c + N
	if s == 0 {
		goto ah
	}
	*(*uint16)(unsafe.Add(a, uint32(aT+d<<1)+12)) = uint16(ac)
ai:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d + bs
	bt = E + bs
	if bt != f {
		ab = N
		E = bt
		goto N
	}
	aU = N
	goto g
t:
	s = bc
	ag = ab
	goto k
aj:
	Fn10017(m, 42, 46888)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.F64_lt(O, float64(0)) != 0 {
		goto al
	}
	ba = 2147483647
am:
	if base.F64_ne(O, O) != 0 {
		goto an
	}
	bb = ba
ao:
	ac = bb
	goto Q
O:
	if az != 67 {
		goto aj
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(E)
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	Fn8877(m, b+64, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		dn = *(*float64)(unsafe.Add(a, uint32(b)+64))
		y = dn
		goto P
	}
ak:
	return 0
al:
	ba = -2147483648
	goto am
an:
	bb = 0
	goto ao
c:
	bg = 2147483647
	if uint32(H) < uint32(bg) {
		goto ap
	}
	I = bg
aq:
	aJ = c + I
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d
	if d < bh {
		s = 1
		ag = I
		goto k
	}
	aK = a9 + ab
	aL = a9 + I
	bi = d
ar:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cN)
	bj = 1
	bk = bi + -1
	if bk != 0 {
		aK = aK + bj
		aL = aL + 2
		bi = bk
		goto ar
	}
	s = bj
	ag = I
	goto k
R:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bd+19)>>3))+uint32(_consts[60]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[61]))))
	aF = bf * 12
	p = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	cv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[63])))
	if uint32(cv) <= uint32(p) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62]))) = p + ae
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[64]))
	cy = 254
	*(*uint8)(unsafe.Add(a, uint32(cx+int32(uint32(p)>>4)))) = uint8(cy)
	if ae == cw {
		H = p
		goto c
	}
	base.MemoryFill(m, c+p, int32(0), ae)
	H = p
	goto c
at:
	H = aE
	goto c
au:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = cs
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	dF = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(dF) >> 20)
	ct = *(*int32)(unsafe.Add(a, _consts[67]))
	cu = Fn9991(m, ct, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = n + 32
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62]))) = o + ad
	cn = *(*int32)(unsafe.Add(a, _consts[64]))
	co = -2
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(o)>>4)))) = uint8(co)
	if ad == 0 {
		aE = o
		goto l
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cq+o, cp, ad)
	aE = o
	goto l
S:
	cj = 0
	dC = *(*int64)(unsafe.Add(a, _consts[68]))
	dD = *(*int64)(unsafe.Add(a, _consts[69]))
	by = dC + dD
	dE = Fn10050(m)
	a = m.M
	if by < dE {
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, by)
	a = m.M
aw:
	if !(uint32(F) < 8193) {
		ck = Fn10052(m, F, 0)
		a = m.M
		aE = ck
		goto l
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[60]))))
	cl = Fn10048(m, aC)
	a = m.M
	if cl == 0 {
		goto au
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[61]))))
	aD = aC * 12
	o = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62])))
	cm = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	if uint32(cm) <= uint32(o) {
		F = ad
		goto u
	}
	goto av
as:
	cz = m.G0
	q = cz - 32
	m.G0 = q
	G = ae
x:
	cA = *(*int32)(unsafe.Add(a, _consts[59]))
	if cA != 0 {
		goto ax
	}
	Fn10023(m)
	a = m.M
	goto x
ay:
	H = aI
	goto c
az:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = cK
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	dJ = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dJ) >> 20)
	cL = *(*int32)(unsafe.Add(a, _consts[67]))
	cM = Fn9991(m, cL, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = q + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[62]))) = r + af
	cF = *(*int32)(unsafe.Add(a, _consts[64]))
	cG = -2
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(r)>>4)))) = uint8(cG)
	if af == 0 {
		aI = r
		goto m
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cI+r, cH, af)
	aI = r
	goto m
ax:
	cB = 0
	dG = *(*int64)(unsafe.Add(a, _consts[68]))
	dH = *(*int64)(unsafe.Add(a, _consts[69]))
	bz = dG + dH
	dI = Fn10050(m)
	a = m.M
	if bz < dI {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bz)
	a = m.M
aB:
	if !(uint32(G) < 8193) {
		cC = Fn10052(m, G, 0)
		a = m.M
		aI = cC
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[60]))))
	cD = Fn10048(m, aG)
	a = m.M
	if cD == 0 {
		goto az
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[61]))))
	aH = aG * 12
	r = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[62])))
	cE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63])))
	if uint32(cE) <= uint32(r) {
		G = af
		goto x
	}
	goto aA
ap:
	I = H
	goto aq
ag:
	bl = d<<1 + 2
	bm = bl << (uint(s) % 32)
	bn = int32(int64(bm) + int64(int32(12)))
	if uint32(bn) < 8193 {
		goto aC
	}
	cP = m.G0
	t = cP - 32
	m.G0 = t
	J = bn
y:
	cQ = *(*int32)(unsafe.Add(a, _consts[59]))
	if cQ != 0 {
		goto aD
	}
	Fn10023(m)
	a = m.M
	goto y
d:
	bp = 2147483647
	if uint32(L) < uint32(bp) {
		goto aE
	}
	ak = bp
aF:
	al = c + ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	bq = d << (uint(s&31) % 32)
	if bq == 0 {
		N = ak
		goto w
	}
	br = 12
	base.MemoryCopy(m, al+br, c+ag+br, bq)
	N = ak
	goto w
aC:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(bm)+int64(int32(19))))>>3))+uint32(_consts[60]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[61]))))
	aP = bo * 12
	v = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[63])))
	if uint32(c3) <= uint32(v) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62]))) = v + ai
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[64]))
	c6 = 254
	*(*uint8)(unsafe.Add(a, uint32(c5+int32(uint32(v)>>4)))) = uint8(c6)
	if ai == c4 {
		L = v
		goto d
	}
	base.MemoryFill(m, c+v, int32(0), ai)
	L = v
	goto d
aH:
	L = aO
	goto d
aI:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = c0
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	dN = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(dN) >> 20)
	c1 = *(*int32)(unsafe.Add(a, _consts[67]))
	c2 = Fn9991(m, c1, 33555012, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = t + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62]))) = u + ah
	cV = *(*int32)(unsafe.Add(a, _consts[64]))
	cW = -2
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(u)>>4)))) = uint8(cW)
	if ah == 0 {
		aO = u
		goto n
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cY+u, cX, ah)
	aO = u
	goto n
aD:
	cR = 0
	dK = *(*int64)(unsafe.Add(a, _consts[68]))
	dL = *(*int64)(unsafe.Add(a, _consts[69]))
	bA = dK + dL
	dM = Fn10050(m)
	a = m.M
	if bA < dM {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bA)
	a = m.M
aK:
	if !(uint32(J) < 8193) {
		cS = Fn10052(m, J, 0)
		a = m.M
		aO = cS
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[60]))))
	cT = Fn10048(m, aM)
	a = m.M
	if cT == 0 {
		goto aI
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[61]))))
	aN = aM * 12
	u = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	cU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	if uint32(cU) <= uint32(u) {
		J = ah
		goto y
	}
	goto aJ
aG:
	c7 = m.G0
	w = c7 - 32
	m.G0 = w
	K = ai
z:
	c8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if c8 != 0 {
		goto aL
	}
	Fn10023(m)
	a = m.M
	goto z
aM:
	L = aS
	goto d
aN:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = di
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	dR = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(dR) >> 20)
	dj = *(*int32)(unsafe.Add(a, _consts[67]))
	dk = Fn9991(m, dj, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = w + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62]))) = x + aj
	dd = *(*int32)(unsafe.Add(a, _consts[64]))
	de = -2
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(x)>>4)))) = uint8(de)
	if aj == 0 {
		aS = x
		goto o
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, dg+x, df, aj)
	aS = x
	goto o
aL:
	c9 = 0
	dO = *(*int64)(unsafe.Add(a, _consts[68]))
	dP = *(*int64)(unsafe.Add(a, _consts[69]))
	bB = dO + dP
	dQ = Fn10050(m)
	a = m.M
	if bB < dQ {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bB)
	a = m.M
aP:
	if !(uint32(K) < 8193) {
		da = Fn10052(m, K, 0)
		a = m.M
		aS = da
		goto o
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[60]))))
	db = Fn10048(m, aQ)
	a = m.M
	if db == 0 {
		goto aN
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[61]))))
	aR = aQ * 12
	x = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	dc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[63])))
	if uint32(dc) <= uint32(x) {
		K = aj
		goto z
	}
	goto aO
aE:
	ak = L
	goto aF
ah:
	*(*uint8)(unsafe.Add(a, uint32(aT+d)+12)) = uint8(ac)
	goto ai
}
func Fn9270(m *base.Module) int32 {
	a := m.M
	var br, bs, b, bt, f, T, bu, bv, bw, bx, by, bz, bA, U, V, W int32
	var h, bB, c, X, Y, g, bC, bD, bE, bF, bG, bH, bI, Z, D, bJ int32
	var bK, B, aa, bL, C, bM, bN, ab, ac, E, ad, ae, af, F, G, ag int32
	var bO, bP, bQ, bR, bS, ah, ai, aj, d, bT, bU, i, ak, bV, bW, bX int32
	var bY, bZ, b0, b1, al, am, e, b2, b3, b4, b5, b6, b7, b8, an, ao int32
	var b9, ca, cb, cc, cd, ce, cf, ap, aq, cg, ar, ch, j, ci, as, H int32
	var cj, at, k, ck, cl, au, av, cm, cn, l, aw, co, cp, cq, cr, cs int32
	var ct, cu, ax, ay, n, cv, cw, cx, cy, cz, cA, cB, az, I, J, cC int32
	var aA, cD, cE, o, cF, aB, K, cG, aC, p, cH, cI, aD, aE, cJ, cK int32
	var cL, aF, aG, aH, aI, cM, aJ, aK, cN, q, aL, L, cO, aM, r, cP int32
	var cQ, aN, aO, cR, aP, cS, cT, s, cU, aQ, N, cV, aR, t, cW, cX int32
	var aS, aT, cY, aU, cZ, c0, u, c1, aV, O, c2, aW, v, c3, c4, aX int32
	var aY, c5, c6, c7, c8, aZ, P, Q, c9, da, a0, a1, a2, a3, db, dc int32
	var dd, R, de, S, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv float64
	var dw, dx, dy, w, a4, a5, dz, dA, dB, dC, dD, dE, x, a6, a7, dF float64
	var y, a8, a9, z, ba, bb, A, bc, bd, dG float64
	var dH, dI, dJ, be, dK, bf, dL, bg, dM, bh, dN, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bv, by, bB, bD, bG, bU, bW, bZ, b3, b6, ca, cd, cg, cm, cn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cp, cs, cw, cz, cD, cJ, cK, cM, cR, cS, cY, cZ, c5, c9, db, dd
	br = 0
	bs = m.G0
	b = bs - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[70]))
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	T = *(*int32)(unsafe.Add(a, _consts[72]))
	if T <= f {
		h = f
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[72]))
	if bu <= f {
		U = -1
		goto f
	}
	dg = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dg, float64(0)) != 0 {
		goto z
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*float64)(unsafe.Add(a, _consts[74]))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(dh)+f<<1)+4)))
	V = bx
A:
	if V != 94 {
		h = f
		goto e
	}
	W = f + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = W
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4607182418800017408
	h = W
e:
	if T <= h {
		S = h
		goto g
	}
	bB = 0
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	X = bt & 16
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	g = h
B:
	bC = *(*int32)(unsafe.Add(a, _consts[72]))
	if bC <= g {
		Z = -1
		goto h
	}
	dj = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dj, float64(0)) != 0 {
		goto C
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = *(*float64)(unsafe.Add(a, _consts[74]))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(dk)+g<<1)+4)))
	D = bF
D:
	if D == 93 {
		goto E
	}
	if D != -1 {
		goto F
	}
	S = g
g:
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	bq = 4676385680652238848
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn9243(m, S, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = U
	goto A
z:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	di = *(*float64)(unsafe.Add(a, _consts[74]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(di)+f)+4)))
	U = bA
	goto f
G:
	S = R
	goto g
F:
	d = Fn9271(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if d != -2 {
		goto H
	}
	bU = 0
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
	if ak <= i {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[72]))
	if bV <= i {
		al = -1
		goto i
	}
	dq = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dq, float64(0)) != 0 {
		goto I
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*float64)(unsafe.Add(a, _consts[74]))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+base.I32_trunc_sat_f64_u(dr)+i<<1)+4)))
	am = bY
J:
	if am != 45 {
		goto b
	}
	e = i + 1
	if ak <= e {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b2 <= e {
		an = -1
		goto j
	}
	dt = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dt, float64(0)) != 0 {
		goto K
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	du = *(*float64)(unsafe.Add(a, _consts[74]))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(du)+e<<1)+4)))
	ao = b5
L:
	if ao == 93 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b9 <= e {
		ap = -1
		goto k
	}
	dw = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dw, float64(0)) != 0 {
		goto M
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = *(*float64)(unsafe.Add(a, _consts[74]))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(dx)+e<<1)+4)))
	aq = cc
N:
	if aq == -1 {
		goto b
	}
	if X != 0 {
		goto O
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = e
	ar = b + 160
	ch = m.G0
	j = ch - 16
	m.G0 = j
	ci = *(*int32)(unsafe.Add(a, _consts[75]))
	as = (ci + 1) << 3
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	if as <= H {
		goto P
	}
	if H != 0 {
		goto Q
	}
	w = float64(4096)
R:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto l
	}
	at = base.I32_trunc_sat_f64_s(w)
S:
	k = at
T:
	if k < as {
		k = k << 1
		goto T
	}
	Fn8829(m, j, k)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*float64)(unsafe.Add(a, uint32(j)))
	a5 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto m
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[75]))
	au = cl << 3
	if au == ck {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, av+base.I32_trunc_sat_f64_u(a4), av+base.I32_trunc_sat_f64_u(a5), au)
m:
	*(*int64)(unsafe.Add(a, _consts[78])) = dJ
	cm = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = a4
	*(*int32)(unsafe.Add(a, _consts[76])) = k
P:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(ar))) = be
	m.G0 = j + 16
U:
	aZ = 45
	P = aZ
	Q = aZ
n:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[75]))
	dG = *(*float64)(unsafe.Add(a, _consts[77]))
	a0 = da<<3 + base.I32_trunc_sat_f64_u(dG)
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto V
	}
	a2 = a1
W:
	a3 = Y + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(a3))) = P
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = dc + 1
b:
	dd = 0
	R = *(*int32)(unsafe.Add(a, _consts[71]))
	de = *(*int32)(unsafe.Add(a, _consts[72]))
	if R < de {
		g = R
		goto B
	}
	goto G
E:
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = g + 1
	dH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	bK = *(*int32)(unsafe.Add(a, _consts[75]))
	B = Fn9248(m, c, bK-c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	if aa&2 == bJ {
		C = B
		goto o
	}
	if B < 1 {
		C = B
		goto o
	}
	bL = Fn9247(m, c, B, base.B2i32(aa&144 == 0))
	a = m.M
	C = bL
o:
	dm = *(*float64)(unsafe.Add(a, uint32(b+64)))
	if base.F64_ne(dm, float64(0)) != 0 {
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = C
	G = bM
Y:
	if F != 1 {
		goto d
	}
	do = *(*float64)(unsafe.Add(a, _consts[77]))
	ag = G + base.I32_trunc_sat_f64_u(do) + c<<3
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bO != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bP < 1114111 {
		goto d
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	bR = Fn8843(m, 3, bQ)
	a = m.M
	aj = bR
Z:
	m.G0 = b + 176
	return aj
h:
	D = Z
	goto D
C:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	dl = *(*float64)(unsafe.Add(a, _consts[74]))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(dl)+g)+4)))
	Z = bI
	goto h
X:
	bN = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn9248(m, c, C)
	a = m.M
	E = Fn9250(m, c, ac, 1114111)
	a = m.M
	ad = E << 3
	if ad == bN {
		goto aa
	}
	dn = *(*float64)(unsafe.Add(a, _consts[77]))
	ae = ab + base.I32_trunc_sat_f64_u(dn)
	af = 3
	base.MemoryCopy(m, ae+c<<(uint(af)%32), ae+(ac+c)<<(uint(af)%32), ad)
aa:
	*(*int32)(unsafe.Add(a, _consts[75])) = E + c
	F = E
	G = ab
	goto Y
d:
	bS = 0
	ah = Fn8843(m, 2, bS)
	a = m.M
	dp = *(*float64)(unsafe.Add(a, _consts[79]))
	ai = G + ah*24 + base.I32_trunc_sat_f64_u(dp)
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	aj = ah
	goto Z
ab:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = 4676402173326655488
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	Fn9243(m, d, b+48)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = 4676396675768516608
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	Fn9243(m, d, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = 4676396675768516608
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	Fn9243(m, e, b+16)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if d < 0 {
		goto b
	}
	cn = 0
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	aw = *(*int32)(unsafe.Add(a, _consts[72]))
	if aw <= l {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, _consts[72]))
	if co <= l {
		ax = -1
		goto p
	}
	dz = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dz, float64(0)) != 0 {
		goto ad
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = *(*float64)(unsafe.Add(a, _consts[74]))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cq+base.I32_trunc_sat_f64_u(dA)+l<<1)+4)))
	ay = cr
ae:
	if ay != 45 {
		goto c
	}
	n = l + 1
	if aw <= n {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, _consts[72]))
	if cv <= n {
		az = -1
		goto q
	}
	dC = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(dC, float64(0)) != 0 {
		goto af
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, _consts[74]))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx+base.I32_trunc_sat_f64_u(dD)+n<<1)+4)))
	I = cy
ag:
	if I == -1 {
		goto c
	}
	if I == 93 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	J = Fn9271(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if J != -2 {
		goto ah
	}
	if X != 0 {
		goto ac
	}
	aA = b + 160
	cD = 0
	cE = m.G0
	o = cE - 16
	m.G0 = o
	cF = *(*int32)(unsafe.Add(a, _consts[75]))
	aB = (cF + 1) << 3
	K = *(*int32)(unsafe.Add(a, _consts[76]))
	if aB <= K {
		goto ai
	}
	if K != 0 {
		goto aj
	}
	x = float64(4096)
ak:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aC = base.I32_trunc_sat_f64_s(x)
al:
	p = aC
am:
	if p < aB {
		p = p << 1
		goto am
	}
	Fn8829(m, o, p)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)))
	a7 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(a7, float64(0)) != 0 {
		goto s
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[75]))
	aD = cI << 3
	if aD == cH {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aE+base.I32_trunc_sat_f64_u(a6), aE+base.I32_trunc_sat_f64_u(a7), aD)
s:
	*(*int64)(unsafe.Add(a, _consts[78])) = dK
	cJ = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = a6
	*(*int32)(unsafe.Add(a, _consts[76])) = p
ai:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(aA))) = bf
	m.G0 = o + 16
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[75]))
	dF = *(*float64)(unsafe.Add(a, _consts[77]))
	aF = cL<<3 + base.I32_trunc_sat_f64_u(dF)
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto an
	}
	aH = aG
ao:
	aI = Y + aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(aI))) = d
	cM = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = aJ + 1
	aK = b + 160
	cN = m.G0
	q = cN - 16
	m.G0 = q
	aL = (aJ + 2) << 3
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	if aL <= L {
		goto ap
	}
	if L != 0 {
		goto aq
	}
	y = float64(4096)
ar:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aM = base.I32_trunc_sat_f64_s(y)
as:
	r = aM
at:
	if r < aL {
		r = r << 1
		goto at
	}
	Fn8829(m, q, r)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*float64)(unsafe.Add(a, uint32(q)))
	a9 = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(a9, float64(0)) != 0 {
		goto u
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[75]))
	aN = cQ << 3
	if aN == cP {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aO+base.I32_trunc_sat_f64_u(a8), aO+base.I32_trunc_sat_f64_u(a9), aN)
u:
	*(*int64)(unsafe.Add(a, _consts[78])) = dL
	cR = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = a8
	*(*int32)(unsafe.Add(a, _consts[76])) = r
ap:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(aK))) = bg
	m.G0 = q + 16
	goto U
a:
	return 0
i:
	am = al
	goto J
I:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = *(*float64)(unsafe.Add(a, _consts[74]))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+base.I32_trunc_sat_f64_u(ds)+i)+4)))
	al = b1
	goto i
j:
	ao = an
	goto L
K:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = *(*float64)(unsafe.Add(a, _consts[74]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+base.I32_trunc_sat_f64_u(dv)+e)+4)))
	an = b8
	goto j
k:
	aq = ap
	goto N
M:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*float64)(unsafe.Add(a, _consts[74]))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+base.I32_trunc_sat_f64_u(dy)+e)+4)))
	ap = cf
	goto k
l:
	cj = Fn10005(m, w)
	a = m.M
	at = cj
	goto S
Q:
	w = base.F64_convert_i32_s(H)
	goto R
c:
	aU = b + 160
	cZ = 0
	c0 = m.G0
	u = c0 - 16
	m.G0 = u
	c1 = *(*int32)(unsafe.Add(a, _consts[75]))
	aV = (c1 + 1) << 3
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	if aV <= O {
		goto au
	}
	if O != 0 {
		goto av
	}
	A = float64(4096)
aw:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	aW = base.I32_trunc_sat_f64_s(A)
ax:
	v = aW
ay:
	if v < aV {
		v = v << 1
		goto ay
	}
	Fn8829(m, u, v)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(u)))
	bd = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(bd, float64(0)) != 0 {
		goto w
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[75]))
	aX = c4 << 3
	if aX == c3 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aY+base.I32_trunc_sat_f64_u(bc), aY+base.I32_trunc_sat_f64_u(bd), aX)
w:
	*(*int64)(unsafe.Add(a, _consts[78])) = dN
	c5 = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = bc
	*(*int32)(unsafe.Add(a, _consts[76])) = v
au:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(aU))) = bi
	m.G0 = u + 16
	P = d
	Q = d
	goto n
p:
	ay = ax
	goto ae
ad:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = *(*float64)(unsafe.Add(a, _consts[74]))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+base.I32_trunc_sat_f64_u(dB)+l)+4)))
	ax = cu
	goto p
q:
	I = az
	goto ag
af:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*float64)(unsafe.Add(a, _consts[74]))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+base.I32_trunc_sat_f64_u(dE)+n)+4)))
	az = cB
	goto q
ah:
	if J < d {
		goto ab
	}
	aP = b + 160
	cS = 0
	cT = m.G0
	s = cT - 16
	m.G0 = s
	cU = *(*int32)(unsafe.Add(a, _consts[75]))
	aQ = (cU + 1) << 3
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	if aQ <= N {
		goto az
	}
	if N != 0 {
		goto aA
	}
	z = float64(4096)
aB:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto x
	}
	aR = base.I32_trunc_sat_f64_s(z)
aC:
	t = aR
aD:
	if t < aQ {
		t = t << 1
		goto aD
	}
	Fn8829(m, s, t)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ba = *(*float64)(unsafe.Add(a, uint32(s)))
	bb = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(bb, float64(0)) != 0 {
		goto y
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[75]))
	aS = cX << 3
	if aS == cW {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aT+base.I32_trunc_sat_f64_u(ba), aT+base.I32_trunc_sat_f64_u(bb), aS)
y:
	*(*int64)(unsafe.Add(a, _consts[78])) = dM
	cY = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = ba
	*(*int32)(unsafe.Add(a, _consts[76])) = t
az:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(aP))) = bh
	m.G0 = s + 16
	P = d
	Q = J
	goto n
r:
	cG = Fn10005(m, x)
	a = m.M
	aC = cG
	goto al
aj:
	x = base.F64_convert_i32_s(K)
	goto ak
an:
	aH = aF
	goto ao
t:
	cO = Fn10005(m, y)
	a = m.M
	aM = cO
	goto as
aq:
	y = base.F64_convert_i32_s(L)
	goto ar
x:
	cV = Fn10005(m, z)
	a = m.M
	aR = cV
	goto aC
aA:
	z = base.F64_convert_i32_s(N)
	goto aB
v:
	c2 = Fn10005(m, A)
	a = m.M
	aW = c2
	goto ax
av:
	A = base.F64_convert_i32_s(O)
	goto aw
V:
	a2 = a0
	goto W
}
