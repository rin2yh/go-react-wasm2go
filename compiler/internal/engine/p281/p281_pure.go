package p281

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p280"
	"unsafe"
)

func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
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
func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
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
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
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
func Fn550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))))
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
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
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
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))))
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
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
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
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[13])))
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
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[14])))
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
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
func Fn1767(m *base.Module, l0 int32, l1 int32) {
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
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2164(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, r, e, j, W, k, n, X, s, t, u, Y, Z int32
	var v, aa, f, l, ab, c, w, ac, ad, ae, af, ag, ah, ai, aj int32
	var d, ak, al, am, an, x, y, z, A, ao, B, ap, aq, C, ar, as int64
	var at, au, D, av, aw, ax, ay, az, aA, aB, aC, E, F, G, aD, o int64
	var H, I, J, aE, p, K, L, N, O, aF, q, P, Q, aG, aH int64
	var aI, aJ, aK, g, h, aL, R, S, i float64
	T = m.G0
	b = T - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(U-(b+320)) < 131073 {
		goto e
	}
	Fn8678(m, b+320)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ak == 7 {
		goto m
	}
	j = r
n:
	if j == 0 {
		k = r
		goto o
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = W
o:
	if k == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != k {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	s = e + X
	t = n & 65535
	u = t << 3
	al = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	aJ = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aJ
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	Fn10157(m, b+272, b+152, 262944, 3092568)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	v = e + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(v)+848)))
	aK = *(*float64)(unsafe.Add(a, uint32(v)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn10157(m, b+224, b+136, 45288, 3092640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	C = *(*int64)(unsafe.Add(a, uint32(b)+232))
	h = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = b + 208
	l = b + 120
	ab = m.G0
	c = ab - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if w == 6 {
		goto q
	}
	if w != 33 {
		goto r
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	Fn8721(m, c+32, c+16)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	Fn8779(m, f, c)
	a = m.M
g:
	m.G0 = c + 48
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(D+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+208))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	j = base.I32_trunc_sat_f64_u(aI)
	goto n
f:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	Fn9162(m, b+304, b+168, 245536, 3092496)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*float64)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(aL))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ae)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+256, 8)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn10157(m, b+240, b+88, 376, 3092712)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	Fn9306(m, b+224, b+72, b+56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = B + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	F = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(F) {
		goto u
	}
	G = F
v:
	o = G
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	H = C + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	I = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(I) {
		goto x
	}
	J = I
y:
	p = J
k:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	i = *(*float64)(unsafe.Add(a, uint32(b)+304))
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	L = K + -1
	if 3 < uint64(L) {
		goto d
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	N = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(N) {
		goto A
	}
	O = N
B:
	q = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	aG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn9895(m, l0, b+40, b+24, b+8, 3, b+184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.G0 = b + 2368
	return
s:
	if D == 0 {
		goto i
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	af = Fn10003(m, b+104)
	a = m.M
	if af == 0 {
		goto i
	}
	goto h
b:
	o = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto j
t:
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	aD = Fn9997(m, g)
	a = m.M
	o = aD
	goto j
u:
	G = 9221120237041090560
	goto v
c:
	p = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto k
w:
	if base.F64_ge(h, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
D:
	aE = Fn9997(m, h)
	a = m.M
	p = aE
	goto k
x:
	J = 9221120237041090560
	goto y
d:
	q = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
E:
	aF = Fn9997(m, i)
	a = m.M
	q = aF
	goto l
A:
	O = 9221120237041090560
	goto B
}
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aH = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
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
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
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
	aL = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))))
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
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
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
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[26])))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[27])))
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
func Fn3501(m *base.Module, l0 int32, l1 int32) {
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
	Fn3492(m, b+352, W, b+64)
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
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[28]))))
	aL = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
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
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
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
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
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
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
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
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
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
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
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
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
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
func Fn3845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))))
	aA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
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
func Fn3848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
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
	aL = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aL
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	u = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[10]))))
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[11]))))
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
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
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
func Fn4355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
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
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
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
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aJ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))))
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
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4499(m, a+416, l1, a+192)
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
	Fn4499(m, a+416, l1, a+80)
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
	Fn4499(m, a+416, l1, a)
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
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn4600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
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
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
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
func Fn4935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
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
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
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
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))))
	az = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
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
	Fn5305(m, b+288, l1, b+160, b+144)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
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
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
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
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[49])))
	if L != base.I32_trunc_sat_f64_u(z) {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[50]))) = 0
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
	Fn5928(m, l0, l1, a+16, a)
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
	Fn5927(m, a+384, l1)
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
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[49])))
	if L != base.I32_trunc_sat_f64_u(z) {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[50]))) = 0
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
	Fn5928(m, l0, l1, a+16, a)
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
	Fn5927(m, a+384, l1)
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
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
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
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694470241747468288
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 724472)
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
	Fn9394(m, b+368, b+296, 2480136, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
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
	Fn10157(m, b+416, b+120, 376, 5492184)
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
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694452649561423872
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 722416)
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
	Fn9394(m, b+368, b+296, 2477184, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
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
	Fn10157(m, b+416, b+120, 376, 5486712)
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
func Fn7806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 130270147
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694537999151529984
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694445983772180480
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	if p != 0 {
		goto h
	}
	F = Fn10115(m, 732352)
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
	Fn9394(m, b+368, b+296, 2486976, b+280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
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
	Fn10157(m, b+416, b+120, 376, 5505792)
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
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn7977(m, b+352, b+48, b+32)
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
	Fn7988(m, b, b+16, b)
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
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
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
func Fn8196(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[56])))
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
	k = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[57])))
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
func Fn8391(m *base.Module, l0 int32, l1 int32) {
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
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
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
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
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
func Fn8634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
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
	aI = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))))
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
func Fn9012(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) {
	a := m.M
	var cA, b, at, cB, cC, f, au, cD, cE, h, av, v, i, aw, ax, ay int32
	var az, aA, L, N, aB, aC, aD, aE, aF, aG, O, aH, cF, cG, aI, cH int32
	var cI, aJ, cJ, j, cK, cL, aK, cM, cN, aL, cO, aM, aN, cP, aO, cQ int32
	var aP, aQ, k, cR, cS, aR, aS, w, cT, l, aT, aU, P, aV, aW, aX int32
	var Q, R, aY, aZ, a0, cU, a1, n, S, T, cV, a2, a3, a4, U, a5 int32
	var cW, cX, x, cY, a6, cZ, c0, c1, a7, a8, V, a9, ba, y, bb, bc int32
	var bd, e, be, z, W, c, c2, o, bf, A, p, bg, X, B, bh, c3 int32
	var bi, bj, bk, q, bl, Y, C, bm, c4, bn, bo, bp, bq, D, br, Z int32
	var aa, bs, ab, E, ac, r, ad, bt, s, ae, F, bu, bv, bw, bx, G int32
	var by, bz, c5, c6, bA, bB, af, bC, bD, bE, ag, ah, ai, c7, bF, bG int32
	var c8, H, aj, ak, c9, bH, bI, bJ, al, da, I, db, bK, dc, bL, am int32
	var bM, dd, de, J, df, bN, dg int32
	var bO, bP, bQ, bR, bS, bT, dh, di, dj, bU, dk, bV, bW, dl, bX, bY int64
	var bZ, b0, dm, b1, dn, do, dp, b2, an, b3, t, ao, dq, dr, b4, b5 int64
	var u, b6, b7, b8, ds, dt, b9, ca, cb, cc, cd, du, ce, cf, dv, dw int64
	var cg, ch, ap, dx int64
	var ci, dy, cj, ck, cl, d, dz, cm, cn, co, cp, cq, cr, aq, g, K float64
	var dA, cs, ct, cu, cv, ar, cw, cx, cy, cz, as float64
	cA = m.G0
	b = cA - 128
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	if base.F64_ge(l1, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(base.F64_add(l1, float64(-2.251799813685248e+15)))
o:
	if base.F64_ge(l2, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	h = base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
q:
	av = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(v+f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(v+h)+4))
	if i == aw {
		goto r
	}
	if uint32(i) < uint32(aw) {
		goto s
	}
	ax = 1
t:
	aH = ax
u:
	if -1 < aH {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	ci = float64(0)
	dy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(dy, ci) != 0 {
		goto w
	}
	cj = ci
x:
	*(*float64)(unsafe.Add(a, uint32(l0))) = cj
a:
	m.G0 = b + 128
	return
v:
	if base.F64_lt(base.F64_abs(l1), float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	j = base.F64_lt(l1, float64(0))
z:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(j)
	if base.F64_lt(base.F64_abs(l2), float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	aM = base.F64_lt(l2, float64(0))
B:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(aM)
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	dh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	dj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	aN = Fn10151(m, b+64, b+48)
	a = m.M
	cP = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*int32)(unsafe.Add(a, uint32(aO+f)+4))
	ck = base.F64_convert_i32_s(cQ)
	aP = aO + h
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cl = base.F64_convert_i32_s(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(base.F64_sub(ck, cl), float64(1))
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	dk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dk
	if aN == 2 {
		goto C
	}
	k = aN
D:
	Fn9015(m, b+112, b+32)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if aQ != 1 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aR = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	if aR != 1 {
		goto F
	}
	w = base.I32_trunc_sat_f64_u(d)
G:
	cT = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = l + w
	aU = l + f
	P = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = P + 1
	if uint32(aV) < 2 {
		a1 = cT
		n = P
		goto H
	}
	aW = P << 2
	aX = 4
	bV = base.I64_extend_i32_u(cS)
	Q = w + aW + l + aX
	R = f + aW + l + aX
	aY = aV
	bW = 0
I:
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	bX = bW<<32 | dl
	bY = base.I64_div_u_s(bX, bV)
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(bY)
	bZ = bX - bY*bV
	aZ = -4
	a0 = aY + -1
	if 1 < uint32(a0) {
		Q = Q + aZ
		R = R + aZ
		aY = a0
		bW = bZ
		goto I
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	a1 = base.I32_wrap_i64(bZ)
	n = cU
H:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = n
	if n == 0 {
		goto d
	}
	S = n + -1
	T = w + n<<2 + l + 4
J:
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	if cV != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = S
	a2 = -1
	a3 = S + a2
	if a3 != a2 {
		S = a3
		T = T + -4
		goto J
	}
d:
	dz = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(dz, float64(0)) != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	cm = base.F64_convert_i32_u(a1)
	if j != 0 {
		goto L
	}
	cn = cm
M:
	*(*float64)(unsafe.Add(a, uint32(l0))) = cn
	goto a
n:
	bP = base.I64_trunc_sat_f64_u(base.F64_abs(l1))
	at = Fn10145(m, base.F64_lt(l1, float64(0)), bP)
	a = m.M
	if bP != 0 {
		goto N
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cC+at)+4)) = cB
N:
	f = at
	goto o
p:
	bQ = base.I64_trunc_sat_f64_u(base.F64_abs(l2))
	au = Fn10145(m, base.F64_lt(l2, float64(0)), bQ)
	a = m.M
	if bQ != 0 {
		goto O
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cE+au)+4)) = cD
O:
	h = au
	goto q
r:
	if uint32(i+1) < 2 {
		O = av
		goto c
	}
	ay = 2
	az = i << (uint(ay) % 32)
	aA = 4
	L = h + az + v + aA
	N = f + az + v + aA
	aB = i + ay
P:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if aC != aD {
		goto Q
	}
	aE = -4
	aF = aB + -1
	if uint32(aF) < 3 {
		O = av
		goto c
	}
	L = L + aE
	N = N + aE
	aB = aF
	goto P
s:
	ax = -1
	goto t
c:
	aH = O
	goto u
Q:
	if uint32(aC) < uint32(aD) {
		goto R
	}
	aG = 1
S:
	O = aG
	goto c
R:
	aG = -1
	goto S
w:
	cj = l1
	goto x
y:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_ge(l1, float64(2.251799813685248e+15)) == cF {
		goto T
	}
	aJ = base.I32_trunc_sat_f64_u(base.F64_add(l1, float64(-2.251799813685248e+15)))
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(cG+aJ)))
	j = base.B2i32(cJ != 0)
	goto z
T:
	bR = base.I64_trunc_sat_f64_u(base.F64_abs(l1))
	aI = Fn10145(m, base.F64_lt(l1, float64(0)), bR)
	a = m.M
	if bR != 0 {
		goto V
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cI+aI)+4)) = cH
V:
	aJ = aI
	goto U
A:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.F64_ge(l2, float64(2.251799813685248e+15)) == cK {
		goto W
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
X:
	cO = *(*int32)(unsafe.Add(a, uint32(cL+aL)))
	aM = base.B2i32(cO != 0)
	goto B
W:
	bS = base.I64_trunc_sat_f64_u(base.F64_abs(l2))
	aK = Fn10145(m, base.F64_lt(l2, float64(0)), bS)
	a = m.M
	if bS != 0 {
		goto Y
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cN+aK)+4)) = cM
Y:
	aL = aK
	goto X
C:
	k = cP
	goto D
b:
	return
E:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(ck, float64(1))
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	dm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	Fn9015(m, b+112, b+16)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = cl
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	dn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	g = *(*float64)(unsafe.Add(a, uint32(b)+112))
	Fn9015(m, b+112, b)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+112))
	a7 = base.F64_gt(d, float64(-1)) & base.F64_lt(d, float64(4.294967296e+09))
	if a7 != 1 {
		goto Z
	}
	V = base.I32_trunc_sat_f64_u(d)
aa:
	a9 = base.F64_gt(g, float64(-1)) & base.F64_lt(g, float64(4.294967296e+09))
	if a9 != 1 {
		goto ab
	}
	y = base.I32_trunc_sat_f64_u(g)
ac:
	if base.F64_gt(K, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto e
	}
	bc = base.I32_trunc_sat_f64_u(K)
ad:
	bd = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	be = e + f
	z = *(*int32)(unsafe.Add(a, uint32(be)+4))
	W = e + h
	c = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(W+c<<2+4)))
	o = base.I32_clz(c2)
	bf = e + bc
	A = bf + 8
	p = e + y
	if c == bd {
		goto ae
	}
	bg = c
	X = A
	B = W + 8
	bh = bd
af:
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(c3<<(uint(o)%32)) | int64(bh))
	bi = 4
	do = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bj = bg + -1
	if bj != 0 {
		bg = bj
		X = X + bi
		B = B + bi
		bh = base.I32_wrap_i64(int64(uint64(do<<(uint(base.I64_extend_i32_u(o))%64)) >> 32))
		goto af
	}
ae:
	bk = z - c
	q = p + 8
	if z != 0 {
		goto ag
	}
	bq = 0
ah:
	D = e + V
	br = z << 2
	*(*int32)(unsafe.Add(a, uint32(q+br))) = bq
	Z = bk + 1
	if Z == 0 {
		goto ai
	}
	aa = c << 2
	ab = Z
	ac = y + br - aa + e + 8
	ad = bk
	bs = ab
	E = ac
	r = ad
aj:
	bt = (r + c) << 2
	s = q + bt
	b2 = *(*int64)(unsafe.Add(a, uint32(s+-4)))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(A+aa+-4))))
	b3 = base.I64_div_u_s(b2, an)
	t = b3
	ao = b2 - b3*an
ak:
	if 4294967295 < uint64(t) {
		goto al
	}
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(bf+aa))))
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(p+bt))))
	if uint64(t*dq) <= uint64(ao<<32|dr) {
		u = t
		goto am
	}
al:
	b4 = t + -1
	b5 = ao + an
	if uint64(b5) < 4294967296 {
		t = b4
		ao = b5
		goto ak
	}
	u = b4
am:
	if c == 0 {
		ap = u
		goto f
	}
	b6 = 0
	ae = A
	F = E
	bu = c
	b7 = b6
	b8 = b6
an:
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	b9 = u*dt + b7
	ca = ds - b9&4294967295 + b8
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(ca)
	bv = 4
	cb = 32
	cc = int64(uint64(b9) >> (uint(cb) % 64))
	cd = ca >> (uint(cb) % 64)
	bw = bu + -1
	if bw != 0 {
		ae = ae + bv
		F = F + bv
		bu = bw
		b7 = cc
		b8 = cd
		goto an
	}
	du = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	ce = du - cc + cd
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(ce)
	if 0 <= ce {
		ap = u
		goto f
	}
	bx = c
	G = 0
	cf = 0
ao:
	by = E + G
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(A+G))))
	cg = cf + dv + dw
	*(*uint32)(unsafe.Add(a, uint32(by))) = uint32(cg)
	ch = int64(uint64(cg) >> 32)
	bz = bx + -1
	if bz != 0 {
		bx = bz
		G = G + 4
		cf = ch
		goto ao
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c5 + base.I32_wrap_i64(ch)
	ap = u + -1
f:
	*(*uint32)(unsafe.Add(a, uint32(D+bs<<2+4))) = uint32(ap)
	if r != 0 {
		ab = r
		ac = E + -4
		ad = r + -1
		bs = ab
		E = ac
		r = ad
		goto aj
	}
ai:
	if c == 0 {
		goto ap
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	bA = c
	bB = c6
	af = q
aq:
	bC = af + 4
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	dx = int64(uint64(base.I64_extend_i32_u(bD)<<32|base.I64_extend_i32_u(bB)) >> (uint(base.I64_extend_i32_u(o)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(dx)
	bE = bA + -1
	if bE != 0 {
		bA = bE
		bB = bD
		af = bC
		goto aq
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ag == 0 {
		H = c
		goto ar
	}
	ah = ag + -1
	ai = V + ag<<2 + e + 4
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c7 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ah
	bF = -1
	bG = ah + bF
	if bG != bF {
		ah = bG
		ai = ai + -4
		goto as
	}
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = c8
ar:
	if H == 0 {
		goto g
	}
	aj = H + -1
	ak = y + H<<2 + e + 4
au:
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c9 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aj
	bH = -1
	bI = aj + bH
	if bI != bH {
		aj = bI
		ak = ak + -4
		goto au
	}
g:
	dA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(dA, float64(0)) != 0 {
		goto av
	}
	if a9 == 0 {
		goto aw
	}
	al = base.I32_trunc_sat_f64_u(g)
ax:
	cs = float64(0)
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	I = da + al
	db = *(*int32)(unsafe.Add(a, uint32(I)+4))
	switch db {
	case 0:
		ar = cs
		goto h
	case 1:
		ct = cs
		goto i
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	ar = base.F64_add(base.F64_convert_i32_u(al), float64(2.251799813685248e+15))
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = ar
	goto a
F:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aA
	}
	aS = 0
aB:
	w = aS
	goto G
aA:
	aS = -1
	goto aB
K:
	if aR == 0 {
		goto aC
	}
	U = base.I32_trunc_sat_f64_u(d)
aD:
	a5 = 0
	cW = base.B2i32(k == a5)
	co = float64(0)
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	x = cX + U
	cY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	switch cY {
	case 0:
		aq = co
		goto j
	case 1:
		cp = co
		goto k
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	aq = base.F64_add(base.F64_convert_i32_u(U), float64(2.251799813685248e+15))
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = aq
	goto a
L:
	cn = base.F64_neg(cm)
	goto M
aC:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aG
	}
	a4 = 0
aH:
	U = a4
	goto aD
aG:
	a4 = -1
	goto aH
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = base.F64_add(cp, base.F64_convert_i32_u(cZ))
	if k == a5 {
		goto aI
	}
	cr = cq
aJ:
	aq = cr
	goto j
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 524287 < uint32(a6) {
		goto aF
	}
	cp = base.F64_mul(base.F64_convert_i32_u(a6), float64(4.294967296e+09))
	goto k
aI:
	cr = base.F64_neg(cq)
	goto aJ
Z:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aK
	}
	a8 = 0
aL:
	V = a8
	goto aa
aK:
	a8 = -1
	goto aL
ab:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aM
	}
	ba = 0
aN:
	y = ba
	goto ac
aM:
	ba = -1
	goto aN
e:
	if base.F64_gt(K, float64(0)) != 0 {
		goto aO
	}
	bb = 0
aP:
	bc = bb
	goto ad
aO:
	bb = -1
	goto aP
ag:
	bl = z
	Y = q
	C = be + 8
	bm = 0
aQ:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = int32(int64(c4<<(uint(o)%32)) | int64(bm))
	bn = 4
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bo = base.I32_wrap_i64(int64(uint64(dp<<(uint(base.I64_extend_i32_u(o))%64)) >> 32))
	bp = bl + -1
	if bp != 0 {
		bl = bp
		Y = Y + bn
		C = C + bn
		bm = bo
		goto aQ
	}
	bq = bo
	goto ah
av:
	if a7 == 0 {
		goto aR
	}
	am = base.I32_trunc_sat_f64_u(d)
aS:
	bM = 0
	dd = base.B2i32(k == bM)
	cw = float64(0)
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	J = de + am
	df = *(*int32)(unsafe.Add(a, uint32(J)+4))
	switch df {
	case 0:
		as = cw
		goto l
	case 1:
		cx = cw
		goto m
	case 2:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(J))) = dd
	as = base.F64_add(base.F64_convert_i32_u(am), float64(2.251799813685248e+15))
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = as
	goto a
aw:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aV
	}
	bJ = 0
aW:
	al = bJ
	goto ax
aV:
	bJ = -1
	goto aW
i:
	dc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cu = base.F64_add(ct, base.F64_convert_i32_u(dc))
	if j != 0 {
		goto aX
	}
	cv = cu
aY:
	ar = cv
	goto h
ay:
	bK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 524287 < uint32(bK) {
		goto az
	}
	ct = base.F64_mul(base.F64_convert_i32_u(bK), float64(4.294967296e+09))
	goto i
aX:
	cv = base.F64_neg(cu)
	goto aY
aR:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aZ
	}
	bL = 0
a0:
	am = bL
	goto aS
aZ:
	bL = -1
	goto a0
m:
	dg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cy = base.F64_add(cx, base.F64_convert_i32_u(dg))
	if k == bM {
		goto a1
	}
	cz = cy
a2:
	as = cz
	goto l
aT:
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 524287 < uint32(bN) {
		goto aU
	}
	cx = base.F64_mul(base.F64_convert_i32_u(bN), float64(4.294967296e+09))
	goto m
a1:
	cz = base.F64_neg(cy)
	goto a2
}
