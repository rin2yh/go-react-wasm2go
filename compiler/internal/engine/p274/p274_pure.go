package p274

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p273"
	"math"
	"unsafe"
)

func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, N, l, O, P, n, Q, d, f int32
	var R, o, S, p, q, r, s, T, t, U, V, W, X, e, h, Y int32
	var u, Z, aa, ab, ac, ad int32
	var c, ae, af, ag, ah, i, ai, aj, v, ak, j, w, al, am, an, ao int64
	var g, ap, aq, ar, as, at, au, av, aw, ax, ay, x, az, aA, aB, y int64
	var aC, aD, z, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, A int64
	var aO, B, k, C, aP, D, aQ, aR, E, aS, aT, aU, aV float64
	F = m.G0
	b = F - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	Fn10157(m, b+496, b+288, 710344, 5611272)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if J != 72 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aO))))
	k = base.F64_convert_i32_u(L)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	C = float64(0)
	if base.F64_gt(k, C)|base.F64_lt(k, C) == 1 {
		d = l
		goto d
	}
	e = l
b:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	h = e + l1
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	u = e + Y
	y = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	aS = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn10157(m, b+2560, b+80, 3152, 5611488)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aT
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	aU = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn10157(m, b+2560, b+64, 3152, 5611560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aV
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn10157(m, b+416, b+48, 3152, 5611632)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn9873(m, b+2560, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(l0))) = A
		m.G0 = b + 2576
		return
	}
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = d + l1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	o = d + R
	aP = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn10157(m, b+2560, b+240, 710344, 5611344)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	D = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = D
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto e
	}
h:
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+q))) = p
	w = 37
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(d+r)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(r)
	al = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	aQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aQ
	T = *(*int32)(unsafe.Add(a, uint32(d+s)))
	t = d + T
	am = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	aR = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aR
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn10157(m, b+368, b+224, 710344, 5611416)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	E = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn9876(m, b+336, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn9212(m, b+2560, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = E
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9899(m, b+2560, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto b
i:
	if i != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	e = O
	goto b
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn9872(m, b+2560, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = B
	if 1 < uint64(i+-1) {
		goto i
	}
	k = B
	goto g
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = Fn10003(m, b+256)
	a = m.M
	if Q == P {
		e = n
		goto b
	}
	d = n
	goto d
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, o, e, J, K, L, f, g, N, O, P, Q, l int32
	var d, p, R, S, T, U int32
	var c, n, V, h, q, W, X, Y, i, Z, aa, ab, ac, ad, ae, r int64
	var af, s, ag, ah, t, ai, aj, ak, al, u, am, an, ao, v, ap, aq int64
	var ar, j, w, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, z, aM, A, B, C, D, E, F, aN, aO float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == c {
		goto e
	}
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	aI = *(*float64)(unsafe.Add(a, uint32(e)+72))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn9870(m, b+464, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+416, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = o
	z = aK
	r = ad
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	g = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
a:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	aN = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	l = 2
	Fn9120(m, b+448, l)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	if p != 0 {
		goto k
	}
	R = Fn10115(m, 438880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9394(m, b+416, b+160, 2258520, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9933(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	Fn9120(m, b+480, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	f = L
	z = aL
	r = ae
	goto i
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto m
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
	goto a
j:
	if s == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	N = Fn10003(m, b+224)
	a = m.M
	if N != 0 {
		goto a
	}
	goto c
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+496, b+192, 96784, 3759864)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto a
	}
	goto f
n:
	if t == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	O = Fn10003(m, b+208)
	a = m.M
	if O == 0 {
		goto a
	}
	goto g
o:
	if u == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q != 0 {
		goto f
	}
	goto a
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, L, N, e, O, d, c, P, n, f, Q, o, R int32
	var S, T, U, V, p, q, W, X, r, Y, s, t, Z, aa, u, g int32
	var ab, v, ac, ad, ae, af int32
	var h, w, ag, ah, ai, x, y, aj, ak, al, am, an, ao, ap, aq, ar int64
	var z, i, as, A, B, j, at, C, D, k, au, E, av, aw, ax, ay int64
	var F, az, aA, aB, l, aC, aD, aE, aF, G, H int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP float64
	_ = L
	I = m.G0
	b = I - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn10114(m, l1, 5)
	a = m.M
	O = Fn10113(m, N+2549, e)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + d
	P = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(O)
	Fn10056(m, e)
	a = m.M
	n = 2
	Fn9120(m, b+464, n)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = d + base.I32_trunc_sat_f64_u(aG)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if o != 0 {
		goto c
	}
	R = Fn10115(m, 318312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(R)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	ag = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn9394(m, b+480, b+288, 2228856, b+272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	y = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn9304(m, b+480, b+256, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	aH = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aH
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn9166(m, b+384, b+208, 6328, b+192, 3670656, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(p)
	q = d + p
	z = int64(*(*uint8)(unsafe.Add(a, uint32(q)+1600)))
	aI = *(*float64)(unsafe.Add(a, uint32(q)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = as
	Fn9881(m, b+448, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aJ
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	r = d + X
	B = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1648)))
	aK = *(*float64)(unsafe.Add(a, uint32(r)+1640))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	at = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	Fn9881(m, b+384, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+384))
	C = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aL
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(s)
	t = d + s
	D = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1664)))
	aM = *(*float64)(unsafe.Add(a, uint32(t)+1656))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	au = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn9881(m, b+384, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aN
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	Fn10157(m, b+480, b+80, 129600, 3670728)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ay
	u = 2
	Fn9120(m, b+432, u)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+432))
	g = d + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ab)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if v != 0 {
		goto i
	}
	ac = Fn10115(m, 318424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(ac)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn9394(m, b+384, b+64, 2229000, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	aE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9870(m, b+384, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	G = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aP
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2544
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto j
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, q, r, T, U, g, V, W, X, Y, Z, aa, ab, ac, h int32
	var ad, ae, af, s, t, ag, ah, u, i, j, d, v, ai, aj, w, ak int32
	var x, al, y, z, A, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var B, C, k, D, E, ax, l, ay int32
	var e, az, aA, F, G, aB, aC, aD, aE, H, I, J, aF, aG, aH, aI int64
	var K, L, aJ, aK, aL, aM, n, o, f, aN, aO, N, O, aP, aQ, P int64
	var Q, aR, aS, aT int64
	var aU, aV, c, p, R float64
	_, _, _, _, _ = af, ah, ai, ap, ar
	S = m.G0
	b = S - 2512
	m.G0 = b
	q = -1
	r = 0
i:
	if q == 1 {
		A = r
		goto d
	}
	if 33030144 <= uint32(b+464) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+464)) < 131073 {
		goto e
	}
	Fn8678(m, b+464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	g = 0
	V = Fn10129(m, b+264, g, g)
	a = m.M
	if V == g {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto k
	}
	F = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	Fn10004(m, l0, b+248, b+232)
	a = m.M
a:
	m.G0 = b + 2512
	return
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	aw = int32(m.ExcTag)
	aT = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
d:
	if A != 0 {
		goto o
	}
	aL = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn10157(m, b+352, b+88, 521448, 5508672)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn9870(m, b+320, b+72, b+56, b+40)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		goto p
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = aq + -1
	goto a
j:
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = *(*float64)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(aU))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(Z)
	h = b + 448
f:
	c = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(c, float64(0)) == 0 {
		goto c
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto c
	}
	ad = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(4))
	p = base.F64_convert_i32_s(ad)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = p
	R = p
s:
	if base.F64_eq(R, float64(0)) != 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto u
	}
	K = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	Fn10004(m, l0, b+152, b+136)
	a = m.M
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
q:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn9872(m, b+448, b+216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if base.I32_wrap_i64(H) != 4 {
		goto v
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	J = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	Fn9070(m, b+432, 4, b+184, b+168)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+432))
	R = aV
	goto s
v:
	if H == 1 {
		h = b + 448
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	Fn9067(m, b+384, b+200)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	h = b + 384
	goto f
c:
	p = base.F64_copysign(base.F64_add(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(0.25))), float64(-4))), c)
	goto r
t:
	af = 0
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = s + 1
	*(*int32)(unsafe.Add(a, _consts[10])) = t
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	if s < ag {
		x = t
		goto g
	}
	ah = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	if u <= i {
		v = i
		goto w
	}
	j = i
x:
	if j != 0 {
		goto y
	}
	d = 8
z:
	if d < u {
		j = d
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = d
	v = d
w:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	w = Fn8674(m, aj, v*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = w
	if w != 0 {
		goto A
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	y = al + x*164 + -164
	z = b + 284
	if z == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = 0
	goto d
A:
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	x = ak
	goto g
y:
	d = j << 1
	goto z
B:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = au + -1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == at {
		goto l
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Fn10004(m, l0, b+120, b+104)
	a = m.M
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = as + -1
	goto a
m:
	B = int32(aT)
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	D = b + 284
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if E == 0 {
		goto h
	}
	if D == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax == D {
		goto C
	}
	l = 0
D:
	if l != 0 {
		goto E
	}
	Fn66(m, k, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	q = l
	r = C
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	l = E
	goto D
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, n, f, d, G, o, H, I, p, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, q, r, k, g, W, X, Y int32
	var Z, e, s, aa, h int32
	var c, t, u, v, ab, ac, l, ad, ae, af, ag, ah, ai, aj, ak, i int64
	var al, am, an, ao, ap, aq, ar, as, w, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, x, aV int64
	var aW, aX, y, z, aY, A, B, aZ float64
	C = m.G0
	b = C - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+512)) < 131073 {
		goto d
	}
	Fn8678(m, b+512)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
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
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, F, 2)
	a = m.M
	d = n + f
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aW
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
j:
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aX
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto k
	}
	Fn10056(m, f)
	a = m.M
k:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(v+-1) {
		goto l
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto e
	}
b:
	V = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[14]))))
	k = q * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	if uint32(W) <= uint32(g) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = g + r
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	Y = 72
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(g)>>4)))) = uint8(Y)
	e = g
n:
	s = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	h = aa + e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	Fn10109(m, e, 0, b+16)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aZ
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	Fn10109(m, e, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = b + 2560
	return
a:
	return
e:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto f
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = base.I32_trunc_sat_f64_u(aY)
	if l != 7 {
		goto o
	}
	if o == 0 {
		goto f
	}
o:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = Fn10113(m, H+4701, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(I)
	p = base.I32_wrap_i64(l)
	if p == 81 {
		goto p
	}
	if p != 72 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	if J == 0 {
		goto r
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn10157(m, b+448, b+192, 129848, 4457256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn9870(m, b+464, b+176, b+160, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
s:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aq
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aS
	goto b
l:
	if v == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ac
	G = Fn10003(m, b+352)
	a = m.M
	if G == 0 {
		goto b
	}
	goto e
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	goto g
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	Fn9052(m, b+464, b+240, b+224, b+208)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn10157(m, b+432, b+80, 129848, 6252720)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn9870(m, b+480, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
p:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	Fn8778(m, b+400, b+336)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(w+-1) {
		goto t
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+400))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto i
	}
	goto c
r:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	Fn8724(m, b+464, b+128, b+112, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto s
i:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	Fn10157(m, b+448, b+304, 129848, 4457328)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	Fn9870(m, b+464, b+288, b+272, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
t:
	if w == 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	O = Fn10003(m, b+320)
	a = m.M
	if O == 0 {
		goto c
	}
	goto i
m:
	Z = Fn10019(m, r, 72)
	a = m.M
	e = Z
	goto n
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, g, x, y, z, A int32
	var B, C, D, E, F, G, H, I int32
	var c, h, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, i, d, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, e, aA int64
	var aB, aC, aD, aE, aF, j, k, aG, aH int64
	var aI, aJ, aK, f, l float64
	n = m.G0
	b = n - 2592
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h == c {
		goto e
	}
	if h != 7 {
		goto f
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto e
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	Fn10157(m, b+2576, b+384, 97528, 3095520)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aJ
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	Fn10157(m, b+480, b+368, 128016, 3095592)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	Fn10157(m, b+464, b+352, 128040, 3095664)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn10157(m, b+448, b+336, 128032, 3095736)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	Fn10157(m, b+432, b+320, 244576, 3095808)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Fn10157(m, b+416, b+304, 368, 3095880)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(g)+864)))
	aK = *(*float64)(unsafe.Add(a, uint32(g)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aK
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	Fn9311(m, l0, b+288, b+272)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn9166(m, b+2576, b+256, 97528, b+240, 2214024, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn9166(m, b+2576, b+224, 128016, b+208, 2214096, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9166(m, b+2576, b+192, 128040, b+176, 2214168, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn9166(m, b+2576, b+160, 128032, b+144, 2214240, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	Fn9166(m, b+2576, b+128, 244576, b+112, 2214312, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	Fn9166(m, b+2576, b+96, 368, b+80, 2214384, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	Fn10157(m, b+2576, b+64, 207456, 3095952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = f
	if 1 < uint64(e+-1) {
		goto g
	}
	l = float64(0)
	if base.F64_gt(f, l)|base.F64_lt(f, l) == 1 {
		goto b
	}
c:
	m.G0 = b + 2592
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn10157(m, b+2576, b+32, 207456, 3096024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9166(m, b+2576, b+16, 207456, b, 2214456, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
g:
	if e == 0 {
		goto c
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	F = Fn10003(m, b+48)
	a = m.M
	if F == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, q, c, d, W, e, l, X, r, s, t, Y, Z int32
	var u, f, aa, g, n, ab, v, w, x, ac, ad, y, h, ae, i, o int32
	var af, z, A, B, ag, ah, ai, C, j, aj, k, p, ak, D, E, F int32
	var al, am, an int32
	var G, ao, ap, aq, ar, H, I, J, K, as, at, au, av, aw, ax, L int64
	var N, O, P, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, aT, aU, aV, aW, aX, S int64
	var aY, aZ, a0, a1, a2, a3, a4, a5 float64
	T = m.G0
	b = T - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = W
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[18])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + X
	s = l & 65535
	t = s << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aZ = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aZ
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn9870(m, b+304, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aa
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[19])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ab
	w = n & 65535
	x = w << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	a1 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a1
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9870(m, b+304, b+176, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ae
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[20])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + af
	A = o & 65535
	B = A << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	a3 = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	Fn10157(m, b+320, b+112, 133880, 3978240)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn9870(m, b+304, b+96, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aj
u:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + ak
	E = p & 65535
	F = E << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	a5 = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a5
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn9870(m, b+304, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an == 0 {
		goto w
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
x:
	m.G0 = b + 2400
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(aY)
	goto h
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9162(m, b+304, b+256, 444056, 3978024)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a0)
	goto l
d:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9162(m, b+304, b+192, 241168, 3978096)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a2)
	goto p
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn9162(m, b+304, b+128, 443768, 3978168)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(a4)
	goto t
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	Fn9162(m, b+304, b+48, 444336, 3978312)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
w:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto x
}
func Fn1946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, o, e, J, K, L, f, g, N, O, P, Q, l int32
	var d, p, R, S, T, U int32
	var c, n, V, h, q, W, X, Y, i, Z, aa, ab, ac, ad, ae, r int64
	var af, s, ag, ah, t, ai, aj, ak, al, u, am, an, ao, v, ap, aq int64
	var ar, j, w, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, z, aM, A, B, C, D, E, F, aN, aO float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == c {
		goto e
	}
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	aI = *(*float64)(unsafe.Add(a, uint32(e)+72))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn9870(m, b+464, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+416, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = o
	z = aK
	r = ad
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	g = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
a:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	aN = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	l = 2
	Fn9120(m, b+448, l)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if p != 0 {
		goto k
	}
	R = Fn10115(m, 440568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9394(m, b+416, b+160, 2260032, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9933(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	Fn9120(m, b+480, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	f = L
	z = aL
	r = ae
	goto i
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto m
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
	goto a
j:
	if s == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	N = Fn10003(m, b+224)
	a = m.M
	if N != 0 {
		goto a
	}
	goto c
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+496, b+192, 96784, 3769728)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto a
	}
	goto f
n:
	if t == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	O = Fn10003(m, b+208)
	a = m.M
	if O == 0 {
		goto a
	}
	goto g
o:
	if u == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q != 0 {
		goto f
	}
	goto a
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
}
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, i, N, O, P, Q, R, j, S, g, s, k, l int32
	var t, u, T, h, n, U, v, w, x, V, y, z, e, W, X, Y int32
	var A, Z, aa, ab, ac, ad int32
	var c, ae, af, B, C, D, ag, ah, ai, aj, ak, al, am, an, ao, ap int64
	var aq, E, f, ar, o, F, as, at, p, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, G int64
	var aQ, aR, aS, q, aT, aU, d, aV, aW, H, aX, r, I float64
	J = m.G0
	b = J - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 72 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(N+base.I32_trunc_sat_f64_u(aQ))))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(O)
	j = b + 336
e:
	aS = *(*float64)(unsafe.Add(a, uint32(j)))
	q = base.F64_add(aS, float64(-1))
k:
	if base.F64_ge(q, float64(0)) == 0 {
		goto l
	}
	S = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_trunc_sat_f64_u(aT)
	k = g + s
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ak == 7 {
		goto m
	}
	l = S
n:
	t = g + l
	d = q
o:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	u = 0
	if l == u {
		h = u
		goto p
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	h = T
p:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+5999640+h<<2&28)))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = g + U
	w = n & 65535
	x = w << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	y = v + x + n&65528 + 8
	E = an
q:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = d
	aV = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aV
	if i != 72 {
		goto r
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto g
	}
	e = base.I32_trunc_sat_f64_u(d)
s:
	if 2147483646 < uint32(e) {
		goto h
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(W) <= uint32(e) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(X) <= uint32(e) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+Y+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto t
	}
	p = 1
	r = base.F64_reinterpret_i64(f)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = r
c:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	I = base.F64_add(d, float64(-1))
	if base.F64_ge(I, float64(0)) != 0 {
		d = I
		goto o
	}
l:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2400
	return
a:
	return
j:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	Fn9872(m, b+336, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if base.I32_wrap_i64(B) != 4 {
		goto u
	}
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn9070(m, b+272, 1, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+272))
	q = aR
	goto k
u:
	if B == 1 {
		j = b + 336
		goto e
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	Fn9067(m, b+272, b+208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = b + 272
	goto e
m:
	l = base.I32_trunc_sat_f64_u(aU)
	goto n
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	Fn9162(m, b+272, b+160, 882560, 5999640)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	y = b + 272
	E = aq
	goto q
r:
	if i&-129 != 67 {
		goto v
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	Fn9060(m, b+272, b+112, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	goto c
g:
	if base.F64_gt(d, float64(0)) != 0 {
		goto w
	}
	z = 0
x:
	e = z
	goto s
w:
	z = -1
	goto x
h:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9878(m, b+288, b+80, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(s)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	as = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn9424(m, b+272, b+48, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+272))
	p = at
	r = aX
	goto i
t:
	if f&4398046511104 == 0 {
		goto y
	}
	A = b + 272
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+272))
	o = ar
	H = aW
z:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		r = H
		goto i
	}
	goto b
y:
	o = int64(uint64(f)>>43) & 255
	H = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto z
v:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	Fn9878(m, b+272, b+144, b+128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	goto c
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, Q, q, c, e, R, f, n, S, r, s, t, T int32
	var U, u, g, V, h, o, W, v, w, x, X, Y, Z, y, i, aa int32
	var j, p, ab, z, A, B, ac, ad, ae, af, ag, k, l, C, D, ah int32
	var ai, aj, ak int32
	var d, al, am, an, ao, ap, aq, ar, as, at, E, F, au, av, G, aw int64
	var ax, ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, I, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, J int64
	var aY, aZ, a0, K, L, a1, a2, a3 float64
	N = m.G0
	b = N - 2448
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al == 7 {
		goto i
	}
	e = q
j:
	if e == 0 {
		f = q
		goto k
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = R
k:
	if f == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[23])))
	if int32(uint32(n)>>16) != f {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	r = c + S
	s = n & 65535
	t = s << 3
	*(*int64)(unsafe.Add(a, uint32(r+t+n&65528)+8)) = 0
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))) = uint8(T)
l:
	u = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto m
	}
	g = u
n:
	if g == 0 {
		h = u
		goto o
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = V
o:
	if h == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(o)>>16) != h {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	v = c + W
	w = o & 65535
	x = w << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ar
	a0 = *(*float64)(unsafe.Add(a, uint32(v+x+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = a0
p:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn9889(m, b+304, b+224, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(G+-1) {
		goto q
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+304))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto c
	}
b:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = b + 2448
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_trunc_sat_f64_u(aY)
	goto j
e:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	Fn9166(m, b+2432, b+272, 431160, b+256, 3698880, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(aZ)
	goto n
f:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = at
	Fn9162(m, b+2432, b+240, 431136, 3698952)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto p
c:
	y = 0
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto r
	}
	i = y
s:
	if i == 0 {
		j = y
		goto t
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aa
t:
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(p)>>16) != j {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	z = c + ab
	A = p & 65535
	B = A << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = az
	a2 = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = a2
u:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	if base.I32_wrap_i64(H) != 72 {
		goto v
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	ad = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(a3))+12))
	if ad == 0 {
		goto w
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	Fn10157(m, b+336, b+96, 111680, 3699096)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Fn9870(m, b+2432, b+80, b+64, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	if G == 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Z = Fn10003(m, b+192)
	a = m.M
	if Z != 0 {
		goto b
	}
	goto c
r:
	i = base.I32_trunc_sat_f64_u(a1)
	goto s
g:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn9162(m, b+2432, b+176, 431136, 3699024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto u
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	Fn10157(m, b+320, b+160, 111680, 6213336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	Fn9870(m, b+2432, b+144, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
w:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	k = Fn10049(m, ag, 72)
	a = m.M
	l = c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn10109(m, k, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	aN = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	Fn9301(m, b+2432, b+C, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, Z, aa, s, c, h, ab, i, p, ac, t, u, v, ad, ae int32
	var af, w, j, ag, k, q, ah, x, y, z, ai, aj, ak, A, l, al int32
	var n, r, am, B, C, D, an, ao, ap int32
	var E, aq, ar, as, at, F, G, H, I, au, av, J, aw, ax, ay, az int64
	var aA, aB, K, L, N, O, aC, aD, e, aE, aF, aG, aH, aI, aJ, P int64
	var Q, o, R, S, aK, aL, f int64
	var aM, aN, T, U, aO, aP, d, V, aQ, aR, aS, W, X, g float64
	Y = m.G0
	b = Y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = E
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq == 7 {
		goto i
	}
	h = s
j:
	if h == 0 {
		i = s
		goto k
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ab
k:
	if i == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[26])))
	if int32(uint32(p)>>16) != i {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	t = c + ac
	u = p & 65535
	v = u << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ar
	aN = *(*float64)(unsafe.Add(a, uint32(t+v+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aN
l:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	I = 4688800403880411136
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	Fn9870(m, b+320, b+208, b+192, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(J+-1) {
		goto m
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+320))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
n:
	f = 2
	g = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2432
	return
a:
	return
i:
	h = base.I32_trunc_sat_f64_u(aM)
	goto j
e:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	Fn9162(m, b+2416, b+224, 245184, 3391440)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
c:
	w = 0
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ay == 7 {
		goto o
	}
	j = w
p:
	if j == 0 {
		k = w
		goto q
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ag
q:
	if k == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(q)>>16) != k {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	x = c + ah
	y = q & 65535
	z = y << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = az
	aP = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aP
r:
	K = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	Fn9870(m, b+2416, b+128, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = d
	if 1 < uint64(e+-1) {
		goto s
	}
	V = float64(0)
	if base.F64_gt(d, V)|base.F64_lt(d, V) == 1 {
		goto g
	}
	f = e
	g = d
	goto b
m:
	if J == 0 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	af = Fn10003(m, b+160)
	a = m.M
	if af != 0 {
		goto n
	}
	goto c
o:
	j = base.I32_trunc_sat_f64_u(aO)
	goto p
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	Fn9162(m, b+2416, b+144, 245184, 3391512)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
g:
	A = 0
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aG == 7 {
		goto t
	}
	l = A
u:
	if l == 0 {
		n = A
		goto v
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = al
v:
	if n == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[28])))
	if int32(uint32(r)>>16) != n {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	B = c + am
	C = r & 65535
	D = C << 3
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aH
	aR = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aR
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	R = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	S = 4688800816197271552
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn9876(m, b+272, b+48, b+32, b+16, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		goto x
	}
	W = float64(0)
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ap == 2 {
		goto z
	}
	X = float64(1)
A:
	f = 2
	g = X
	goto b
s:
	if e == 0 {
		f = 0
		g = d
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	ak = Fn10003(m, b+80)
	a = m.M
	if ak == 0 {
		f = e
		g = d
		goto b
	}
	goto g
t:
	l = base.I32_trunc_sat_f64_u(aQ)
	goto u
h:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	Fn9162(m, b+2416, b+64, 244760, 3391584)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
x:
	W = float64(1)
	goto y
z:
	X = W
	goto A
}
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P int32
	var c, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, e, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, f int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, g int64
	var h, i, j, k, l, n float64
	o = m.G0
	b = o - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+464)) < 131073 {
		goto f
	}
	Fn8678(m, b+464)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	Fn9878(m, b+448, b+368, b+352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	Fn9873(m, b+432, b+336, b+320, b+304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	Fn10157(m, b+432, b+288, 97528, 3665544)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	u = Fn10129(m, b+272, 102208, 10)
	a = m.M
	if u != 0 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = af
	Fn10157(m, b+416, b+256, 97528, 3665616)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	w = Fn10129(m, b+240, 98296, 11)
	a = m.M
	if w == 0 {
		goto b
	}
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	Fn10157(m, b+384, b+224, 127912, 3665688)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	if 1 < uint64(d+-1) {
		goto j
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto g
	}
c:
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	Fn10157(m, b+384, b+144, 128088, 3665904)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	av = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	if 1 < uint64(e+-1) {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto h
	}
d:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	Fn10157(m, b+384, b+64, 136208, 3666120)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	aI = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	if 1 < uint64(f+-1) {
		goto l
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+416))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2512
	return
a:
	return
m:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn10157(m, b+400, b+192, 127912, 3665760)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	Fn9166(m, b+384, b+176, 127912, b+160, 3665832, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	if d == 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	y = Fn10003(m, b+208)
	a = m.M
	if y == 0 {
		goto c
	}
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn10157(m, b+384, b+112, 128088, 3665976)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	if E == 0 {
		goto n
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aF
	Fn9166(m, b+384, b+96, 128088, b+80, 3666048, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
k:
	if e == 0 {
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	D = Fn10003(m, b+128)
	a = m.M
	if D == 0 {
		goto d
	}
	goto h
e:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	Fn10157(m, b+384, b+32, 136208, 3666192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	if J == 0 {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9166(m, b+384, b+16, 136208, b, 3666264, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	if f == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	I = Fn10003(m, b+48)
	a = m.M
	if I == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, o, e, J, K, L, f, g, N, O, P, Q, l int32
	var d, p, R, S, T, U int32
	var c, n, V, h, q, W, X, Y, i, Z, aa, ab, ac, ad, ae, r int64
	var af, s, ag, ah, t, ai, aj, ak, al, u, am, an, ao, v, ap, aq int64
	var ar, j, w, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, z, aM, A, B, C, D, E, F, aN, aO float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == c {
		goto e
	}
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	aI = *(*float64)(unsafe.Add(a, uint32(e)+72))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn9870(m, b+464, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+416, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = o
	z = aK
	r = ad
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	g = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
a:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	aN = *(*float64)(unsafe.Add(a, uint32(g)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	l = 2
	Fn9120(m, b+448, l)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if p != 0 {
		goto k
	}
	R = Fn10115(m, 903792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9394(m, b+416, b+160, 2621616, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9933(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	Fn9120(m, b+480, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	f = L
	z = aL
	r = ae
	goto i
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto m
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
	goto a
j:
	if s == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	N = Fn10003(m, b+224)
	a = m.M
	if N != 0 {
		goto a
	}
	goto c
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+496, b+192, 96784, 6190584)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto a
	}
	goto f
n:
	if t == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	O = Fn10003(m, b+208)
	a = m.M
	if O == 0 {
		goto a
	}
	goto g
o:
	if u == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q != 0 {
		goto f
	}
	goto a
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, h, i, d, e, A, f, j, B int32
	var k, l, n, C, D, E, F, G, H, I, J, K, o, c, L, N int32
	var p, O, P int32
	var g, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, q, r, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, s, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	Fn10157(m, b+304, b+256, 125312, 3010776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+304))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	Fn10157(m, b+304, b+240, 97528, 3010848)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Fn10157(m, b+304, b+224, 128016, 3010920)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+304))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	Fn10157(m, b+304, b+208, 128040, 3010992)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+304))
	h = 0
	i = Fn10106(m, h, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto d
	}
	e = h
e:
	if e == 0 {
		f = h
		goto f
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
f:
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + B
	l = j & 65535
	n = l << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	aN = *(*float64)(unsafe.Add(a, uint32(k+n+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aN
g:
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn9881(m, b+288, b+176, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn10112(m, i, 0, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+i))) = 1
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	Fn10157(m, b+304, b+128, 263400, 3011136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+304))
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10157(m, b+304, b+112, 124552, 3011208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aP = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	Fn10157(m, b+304, b+96, 262944, 3011280)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn10157(m, b+304, b+80, 245768, 3011352)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aR = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn10157(m, b+304, b+64, 125896, 3011424)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+312))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	Fn10157(m, b+304, b+48, 125880, 3011496)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn10157(m, b+304, b+32, 263688, 3011568)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+304))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	o = 13
	Fn9120(m, l0, o)
	a = m.M
	aV = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(aV)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aI
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aJ
	L = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aK
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aL
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = aO
	N = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aP
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aR
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = aS
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = aT
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = aU
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if p != 0 {
		goto h
	}
	O = Fn10115(m, 264608)
	a = m.M
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(O)
	aF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn9394(m, b+304, b+16, 2211432, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = b + 2384
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(aM)
	goto e
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	Fn9162(m, b+304, b+192, 264592, 3011064)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto i
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, k, l, f, d, D, E, F, n, o, G, H, I int32
	var J, K, L, N, O, P, Q, g, h, p, R, S, T int32
	var c, q, i, r, s, t, u, U, V, W, X, v, e, w, Y, Z int64
	var aa, x, j, ab, ac, ad, ae, af, ag, ah, y, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, z, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK float64
	A = m.G0
	b = A - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	c = 0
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
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 3
	f = Fn10114(m, l1, l)
	a = m.M
	d = k + f
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aI
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(l) {
		goto c
	}
	Fn10056(m, f)
	a = m.M
c:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	r = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	s = 4691318835263832064
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	Fn9329(m, b+528, b+320, b+304)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	u = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	U = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	W = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	Fn9898(m, b+400, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	v = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aJ
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
d:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(F)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(n)
	o = k + n
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	aK = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	Y = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Y
	Fn9881(m, b+480, b+240, b+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn4197(m, b+464, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = Fn10113(m, I+4737, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(J)
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	ab = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	Fn9876(m, b+512, b+192, b+176, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn10157(m, b+400, b+128, 437960, 4464240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ai
	if y&4294967167 != 67 {
		goto e
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn10157(m, b+400, b+112, 437960, 4464312)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	O = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if O == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	Fn9166(m, b+400, b+96, 437960, b+80, 4464384, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = au
e:
	Fn9120(m, b+400, 2)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aw
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	g = Fn10049(m, Q, 72)
	a = m.M
	h = k + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	Fn10109(m, g, p, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(g)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9309(m, b+496, b+48, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2592
	return
a:
	return
f:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto h
}
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, L, l, e, o, i, p, f, N, q, O, P, Q, R int32
	var S, g, j, T, c, r, U, V, W, X, Y, Z, aa, ab, ac int32
	var d, ad, s, t, u, ae, v, af, ag, ah, w, ai, aj, ak, al, am int64
	var an, ao, k, ap, aq, ar, as, at, au, x, y, av, aw, ax, ay, az int64
	var z, aA, aB, aC, aD, A, B, aE, aF, C, D, E, aG, n, F, G int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, aU, aV, h, aW, aX, H, I float64
	J = m.G0
	b = J - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	L = m.ExcPending
	if L != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l + l1
	aR = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aR
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if s == d {
		goto i
	}
	if s != 7 {
		i = l4
		goto d
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(aS) != 0 {
		i = l4
		goto d
	}
i:
	o = b + 464
	Fn9120(m, o, 2)
	a = m.M
	i = o
d:
	t = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	u = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	p = 2
	Fn9120(m, b+448, p)
	a = m.M
	aT = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = l + base.I32_trunc_sat_f64_u(aT)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4682409355105009664
	aU = *(*float64)(unsafe.Add(a, uint32(b)+464))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aU
	ae = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ae)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if q != 0 {
		goto j
	}
	O = Fn10115(m, 725640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	Fn9394(m, b+368, b+312, 2482296, b+296)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
k:
	aV = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aV
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ai
	Fn10157(m, b+416, b+280, 721384, 5494128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn9870(m, b+400, b+264, b+248, b+232)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = au
	Fn9876(m, b+368, b+216, b+200, b+184, b+168)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+376))
	h = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aW = *(*float64)(unsafe.Add(a, uint32(e)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aW
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2560)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	av = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	g = b + 336
	j = b + 152
	T = m.G0
	c = T - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if r == 6 {
		goto l
	}
	if r != 33 {
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ax
	Fn8721(m, c+32, c+16)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	Fn8779(m, g, c)
	a = m.M
e:
	m.G0 = c + 48
	z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(z+-1) {
		goto n
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+336))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto f
	}
g:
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
j:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U+base.I32_trunc_sat_f64_u(aX))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(W)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto e
f:
	Fn9120(m, b+480, 4)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn10157(m, b+368, b+120, 376, 5494200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
	aE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn9306(m, b+368, b+104, b+88)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = x + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	D = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(D) {
		goto p
	}
	E = D
q:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn9895(m, b+368, b+72, b+56, b+40, 1, b+328)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto r
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	Fn10004(m, l0, b+24, b+8)
	a = m.M
s:
	m.G0 = b + 2560
	return
n:
	if z == 0 {
		goto g
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	X = Fn10003(m, b+136)
	a = m.M
	if X == 0 {
		goto g
	}
	goto f
b:
	n = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto h
o:
	if base.F64_ge(h, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	aG = Fn9997(m, h)
	a = m.M
	n = aG
	goto h
p:
	E = 9221120237041090560
	goto q
r:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto s
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, b, Q, R, o, c, e, S, f, k, T, p, q, r, U, V int32
	var s, g, W, h, l, X, t, u, v, Y, w, i, Z, j, n, aa int32
	var x, y, z, ab, ac, ad, ae, af, ag, A, ah int32
	var d, ai, aj, ak, al, B, C, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, D, E, ay, az, aA, aB, F, aC, aD, G, H, I, aE int64
	var aF, aG, J, aH, aI, K, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT, aU int64
	var aV, aW, aX, aY, aZ, a0, L, N, a1, a2, O float64
	P = m.G0
	b = P - 2432
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+368)) < 131073 {
		goto b
	}
	Fn8678(m, b+368)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ai == 7 {
		goto h
	}
	e = o
i:
	if e == 0 {
		f = o
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = S
j:
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[36])))
	if int32(uint32(k)>>16) != f {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + T
	q = k & 65535
	r = q << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aj
	aW = *(*float64)(unsafe.Add(a, uint32(p+r+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aW
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn10157(m, b+320, b+224, 262944, 3292512)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	s = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto l
	}
	g = s
m:
	if g == 0 {
		h = s
		goto n
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = W
n:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(l)>>16) != h {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + X
	u = l & 65535
	v = u << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ap
	aY = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = aY
o:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	w = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto p
	}
	i = w
q:
	if i == 0 {
		j = w
		goto r
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = Z
r:
	if j == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[38])))
	if int32(uint32(n)>>16) != j {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	x = c + aa
	y = n & 65535
	z = y << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = av
	a0 = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = a0
s:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	Fn9881(m, b+288, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	Fn4919(m, b+2416, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(F+-1) {
		goto t
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto f
	}
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
u:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aV)
	goto i
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	Fn9162(m, b+2416, b+240, 245536, 3292440)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aX)
	goto m
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn9162(m, b+2416, b+208, 290064, 3292584)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
p:
	i = base.I32_trunc_sat_f64_u(aZ)
	goto q
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9162(m, b+2416, b+192, 290008, 3292656)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto s
f:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(G) != 4 {
		goto v
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	Fn9070(m, b+2416, 1, b+96, b+80)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	K = aG
	O = a1
w:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = O
	goto u
t:
	if F == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	ae = Fn10003(m, b+128)
	a = m.M
	if ae == 0 {
		goto g
	}
	goto f
v:
	J = 1
	if G == J {
		A = l4
		goto x
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	Fn9067(m, b+2416, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = b + 2416
x:
	a2 = *(*float64)(unsafe.Add(a, uint32(A)))
	K = J
	O = base.F64_add(a2, float64(-1))
	goto w
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var x, a, y, z, A, B, e, f, C, D, l, E, F, G, H, i int32
	var j, I, J, K, L, g, N, O, P, Q, R, S int32
	var c, T, U, V, W, n, X, Y, Z, aa, ab, ac, ad, ae, af, o int64
	var ag, ah, ai, aj, ak, al, am, an, d, p, ao, q, ap, h, r, s int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, t int64
	var aI, u, v, k, w, aJ, aK float64
	x = m.G0
	a = x - 2720
	m.G0 = a
	if 33030144 <= uint32(a+656) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(y-(a+656)) < 131073 {
		goto d
	}
	Fn8678(m, a+656)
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
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = U
	Fn10157(m, a+640, a+384, 430584, 4161048)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = W
	Fn10157(m, a+624, a+368, 98832, 4161120)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9120(m, a+608, 2)
	b = m.M
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	aI = *(*float64)(unsafe.Add(b, uint32(a)+608))
	f = e + base.I32_trunc_sat_f64_u(aI)
	C = 7
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(C)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 0
	D = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(D)
	l = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[39])))
	if l != 0 {
		goto g
	}
	E = Fn10115(m, 462656)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(E)
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = n
	X = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	Fn9394(m, a+2704, a+352, 2277456, a+336)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = af
	Fn9870(m, a+464, a+320, a+304, a+288)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(o+-1) {
		goto i
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+464))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
b:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 2720
	return
a:
	return
g:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(l)
	goto h
e:
	i = e + l1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	k = *(*float64)(unsafe.Add(b, uint32(i)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto j
	}
	w = float64(0)
	if base.F64_gt(k, w)|base.F64_lt(k, w) == 1 {
		goto c
	}
f:
	aA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aB
	Fn10157(m, a+592, a+48, 430584, 4161336)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aD
	Fn10157(m, a+576, a+32, 435272, 4161408)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a))) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aH
	Fn9881(m, a+2704, a+16, a)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	if o == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ah
	H = Fn10003(m, a+272)
	b = m.M
	if H == 0 {
		goto b
	}
	goto e
c:
	ak = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = al
	Fn10157(m, a+592, a+240, 430584, 4161192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = an
	Fn10157(m, a+560, a+224, 435256, 4161264)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(i)))
	g = e + L
	aJ = *(*float64)(unsafe.Add(b, uint32(g)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = aJ
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = p
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(g)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ao
	aK = *(*float64)(unsafe.Add(b, uint32(g)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = aK
	q = int64(*(*uint8)(unsafe.Add(b, uint32(g)+80)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = q
	ap = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ap
	Fn9870(m, a+512, a+208, a+192, a+176)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = h
	r = 4683253230279327744
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	aq = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = at
	Fn9876(m, a+496, a+160, a+144, a+128, a+112)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = az
	Fn9870(m, a+2704, a+96, a+80, a+64)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	if j&255 == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aj
	I = Fn10003(m, a+256)
	b = m.M
	if I == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, N, l, O, P, n, Q, d, f int32
	var R, o, S, p, q, r, s, T, t, U, V, W, X, e, h, Y int32
	var u, Z, aa, ab, ac, ad int32
	var c, ae, af, ag, ah, i, ai, aj, v, ak, j, w, al, am, an, ao int64
	var g, ap, aq, ar, as, at, au, av, aw, ax, ay, x, az, aA, aB, y int64
	var aC, aD, z, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, A int64
	var aO, B, k, C, aP, D, aQ, aR, E, aS, aT, aU, aV float64
	F = m.G0
	b = F - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	Fn10157(m, b+496, b+288, 710344, 5610840)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if J != 72 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+496))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(aO))))
	k = base.F64_convert_i32_u(L)
g:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	C = float64(0)
	if base.F64_gt(k, C)|base.F64_lt(k, C) == 1 {
		d = l
		goto d
	}
	e = l
b:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	h = e + l1
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	u = e + Y
	y = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	aS = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn10157(m, b+2560, b+80, 3152, 5611056)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aD
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aT
	z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	aU = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	Fn10157(m, b+2560, b+64, 3152, 5611128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	aV = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = aV
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn10157(m, b+416, b+48, 3152, 5611200)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	Fn9873(m, b+2560, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(l0))) = A
		m.G0 = b + 2576
		return
	}
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = d + l1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	o = d + R
	aP = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	v = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ak
	Fn10157(m, b+2560, b+240, 710344, 5610912)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	D = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = D
	if j == 0 {
		goto e
	}
	if j != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto e
	}
h:
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+q))) = p
	w = 37
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(d+r)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(r)
	al = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = al
	aQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aQ
	T = *(*int32)(unsafe.Add(a, uint32(d+s)))
	t = d + T
	am = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	aR = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aR
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn10157(m, b+368, b+224, 710344, 5610984)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 72
	E = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = E
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	ap = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	Fn9876(m, b+336, b+208, b+192, b+176, b+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	Fn9212(m, b+2560, b+144, b+128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = E
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	Fn9899(m, b+2560, b+112, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = d
	goto b
i:
	if i != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	e = O
	goto b
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn9872(m, b+2560, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = B
	if 1 < uint64(i+-1) {
		goto i
	}
	k = B
	goto g
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	P = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = Fn10003(m, b+256)
	a = m.M
	if Q == P {
		e = n
		goto b
	}
	d = n
	goto d
}
func Fn5343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, X, r, d, h, Y, i, k, Z, s, t, u, aa, v int32
	var ab, l, n, w, o, c, x, ac, ad, y, ae, af, ag, ah, z, ai int32
	var aj, j, ak, al, am, an, p, ao int32
	var g, ap, aq, ar, as, A, at, B, C, au, av, aw, ax, e, ay, az int64
	var aA, aB, f, D, E, aC, aD, F, G, aE, H, aF, I, J, K, L int64
	var aG, aH, N, O, P, aI, aJ, aK, Q int64
	var aL, aM, aN, aO, q, R, S, T, U float64
	V = m.G0
	b = V - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+288)) < 131073 {
		goto h
	}
	Fn8678(m, b+288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap == 7 {
		goto j
	}
	h = r
k:
	if h == 0 {
		i = r
		goto l
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = Y
l:
	if i == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[40])))
	if int32(uint32(k)>>16) != i {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	s = d + Z
	t = k & 65535
	u = t << 3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	aM = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aM
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	at = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = B
	v = 0
	aN = *(*float64)(unsafe.Add(a, uint32(b)+272))
	C = A & 4294967295
	if C == 72 {
		l = v
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	Fn9115(m, b+256, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	Fn10116(m, b+128)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+256))
	l = base.I32_trunc_sat_f64_u(aO)
n:
	n = d + l
	w = base.I32_trunc_sat_f64_u(aN)
	o = d + w
	c = v
	q = float64(0)
o:
	if C != 72 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if x <= c {
		goto b
	}
	if uint32(x) <= uint32(c) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ac) <= uint32(c) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = *(*int64)(unsafe.Add(a, uint32(d+ad+c<<3)))
	if e == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(e) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	if base.I32_wrap_i64(G) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(w)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	aF = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	Fn9424(m, b+224, b+80, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
r:
	j = c + 1
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn10157(m, b+208, b+64, 715680, 5480952)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	al = Fn10129(m, b+48, 48168, 5)
	a = m.M
	if al == 0 {
		goto s
	}
	p = 1
	P = 2
t:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if aI != 0 {
		goto u
	}
	if l == 0 {
		goto v
	}
u:
	Fn10117(m)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	Fn9116(m, b+208, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	if p != 0 {
		goto w
	}
	Q = 2
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	if p != 0 {
		goto y
	}
	U = q
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2336
	return
a:
	return
j:
	h = base.I32_trunc_sat_f64_u(aL)
	goto k
i:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	Fn9162(m, b+208, b+160, 243488, 5480880)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
b:
	p = 0
	P = 0
	goto t
c:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	goto d
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	Fn9207(m, b+208, b+112)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(af) < 3 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ag) <= 2 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ah)+16))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
g:
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if 1 < uint64(E+-1) {
		goto B
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto b
	}
	j = c
	goto e
q:
	if e&4398046511104 != 0 {
		y = b + 208
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
f:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	goto g
A:
	if f&4398046511104 != 0 {
		z = b + 176
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
B:
	if E == 0 {
		j = c
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	ai = Fn10003(m, b+96)
	a = m.M
	if ai != 0 {
		goto b
	}
	j = c
	goto e
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	Fn10157(m, b+208, b+16, 715680, 5481024)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = O
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	an = Fn10129(m, b, 715560, 7)
	a = m.M
	if an != 0 {
		goto C
	}
	T = q
D:
	c = j
	q = T
	goto o
C:
	T = float64(1)
	goto D
w:
	Q = P
	goto x
y:
	U = float64(0)
	goto z
}
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, K, k, L, N, O, P, h, l, n, Q int32
	var o, p, d, R, S, T, q, U, V, f, i, W, e, r, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, s, t, aw, ax, ay, az, aA, aB, aC, aD, aE, u, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, v, w, x, y, aN, j, z, A, aO, aP, aQ int64
	var aR, aS, aT, B int64
	var aU, aV, C, aW, aX, aY, g, aZ, D, E float64
	F = m.G0
	b = F - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn10157(m, b+448, b+280, 128032, 4819992)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if J == 5 {
		C = float64(0)
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	k = K + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	aU = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aU
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	Fn10157(m, b+432, b+264, 128032, 4820064)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn9900(m, b+416, b+248, b+232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if O != 0 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	C = aV
i:
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn10157(m, b+416, b+216, 128032, 4820136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(h+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aW
	n = h + l
	as = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	aX = *(*float64)(unsafe.Add(a, uint32(n)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aX
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	Fn10157(m, b+336, b+200, 128032, 4820208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+336))
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	o = 5
	Fn9120(m, b+400, o)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = base.I32_trunc_sat_f64_u(g)
	d = h + p
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(av)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(R)
	S = 49927
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(S)
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(T)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693741402977206272
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693745801023717376
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = s
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if q != 0 {
		goto j
	}
	U = Fn10115(m, 640336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(U)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9394(m, b+336, b+184, 2394528, b+168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	f = b + 304
	i = b + 152
	W = m.G0
	e = W - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto l
	}
	if r != 33 {
		goto m
	}
	aB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	Fn8721(m, e+32, e+16)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	Fn8779(m, f, e)
	a = m.M
e:
	m.G0 = e + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(u+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+304))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2528
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aZ))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Z)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, b+384, 4)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn10157(m, b+368, b+120, 376, 4820280)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn9306(m, b+336, b+104, b+88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+408))
	w = v + -1
	if 3 < uint64(w) {
		goto c
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	x = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(x) {
		goto p
	}
	y = x
q:
	j = y
h:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9895(m, b+352, b+72, b+56, b+40, 1, b+296)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	Fn5869(m, b+336, l1, b+24, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	if u == 0 {
		goto g
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aa = Fn10003(m, b+136)
	a = m.M
	if aa == 0 {
		goto g
	}
	goto f
c:
	j = v<<43 | base.I64_extend_i32_u(p) | -2251799813685248
	goto h
o:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
r:
	aN = Fn9997(m, g)
	a = m.M
	j = aN
	goto h
p:
	y = 9221120237041090560
	goto q
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, I, J, K, k, L, N, O, P, h, l, n, Q int32
	var o, p, d, R, S, T, q, U, V, f, i, W, e, r, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, s, t, aw, ax, ay, az, aA, aB, aC, aD, aE, u, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, v, w, x, y, aN, j, z, A, aO, aP, aQ int64
	var aR, aS, aT, B int64
	var aU, aV, C, aW, aX, aY, g, aZ, D, E float64
	F = m.G0
	b = F - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn10157(m, b+448, b+280, 128032, 4816680)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if J == 5 {
		C = float64(0)
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	k = K + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	aU = *(*float64)(unsafe.Add(a, uint32(k)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aU
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	Fn10157(m, b+432, b+264, 128032, 4816752)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn9900(m, b+416, b+248, b+232)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if O != 0 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+416))
	C = aV
i:
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn10157(m, b+416, b+216, 128032, 4816896)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	aW = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(h+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aW
	n = h + l
	as = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	aX = *(*float64)(unsafe.Add(a, uint32(n)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aX
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = au
	Fn10157(m, b+336, b+200, 128032, 4816968)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+336))
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	o = 5
	Fn9120(m, b+400, o)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = base.I32_trunc_sat_f64_u(g)
	d = h + p
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(av)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(R)
	S = 49927
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(S)
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(T)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4693741402977206272
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693741540416159744
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = s
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if q != 0 {
		goto j
	}
	U = Fn10115(m, 639808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(U)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = t
	aw = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9394(m, b+336, b+184, 2394384, b+168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aA
	f = b + 304
	i = b + 152
	W = m.G0
	e = W - 48
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == 6 {
		goto l
	}
	if r != 33 {
		goto m
	}
	aB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	Fn8721(m, e+32, e+16)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	Fn8779(m, f, e)
	a = m.M
e:
	m.G0 = e + 48
	u = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(u+-1) {
		goto n
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+304))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2528
	return
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+base.I32_trunc_sat_f64_u(aZ))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(Z)>>4) & 1)
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto e
f:
	Fn9120(m, b+384, 4)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn10157(m, b+368, b+120, 376, 4817040)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn9306(m, b+336, b+104, b+88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+408))
	w = v + -1
	if 3 < uint64(w) {
		goto c
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	x = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(x) {
		goto p
	}
	y = x
q:
	j = y
h:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn9895(m, b+352, b+72, b+56, b+40, 1, b+296)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	Fn5869(m, b+336, l1, b+24, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
n:
	if u == 0 {
		goto g
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aa = Fn10003(m, b+136)
	a = m.M
	if aa == 0 {
		goto g
	}
	goto f
c:
	j = v<<43 | base.I64_extend_i32_u(p) | -2251799813685248
	goto h
o:
	if base.F64_ge(g, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
r:
	aN = Fn9997(m, g)
	a = m.M
	j = aN
	goto h
p:
	y = 9221120237041090560
	goto q
}
func Fn6207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, h, c, I, J, K, L, N, O, P, k, i, Q int32
	var R, e, S, T, U, V, W, l, j, X, Y, f int32
	var n, o, p, q, Z, aa, r, s, ab, ac, t, u, ad, ae, v, w int64
	var af, ag, ah, ai, x, y, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, z, A, aF, aG int64
	var aH, aI, aJ, aK, aL, aM int64
	var g, B, C, D, E, d float64
	_, _ = I, J
	F = m.G0
	b = F - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+464)) < 131073 {
		goto h
	}
	Fn8678(m, b+464)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if o != 1 {
		goto i
	}
	if base.F64_eq(g, float64(108)) != 0 {
		goto c
	}
	if base.F64_eq(g, float64(132)) != 0 {
		goto c
	}
	if base.F64_eq(g, float64(17)) != 0 {
		goto d
	}
	if base.F64_ne(g, float64(130)) != 0 {
		goto g
	}
d:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn10157(m, b+448, b+144, 129200, 3796008)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if A != 1 {
		goto j
	}
	f = base.B2i32(z == 1) & base.F64_eq(E, D)
e:
	d = base.F64_convert_i32_s(f)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2512
	return
a:
	return
k:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	Fn10157(m, b+448, b+192, 133880, 3796152)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	V = Fn10154(m, b+176, b+160)
	a = m.M
	d = base.F64_convert_i32_s(V)
	goto b
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn10157(m, b+448, b+304, 150880, 3796080)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	T = Fn10154(m, b+288, b+272)
	a = m.M
	d = base.F64_convert_i32_s(T)
	goto b
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	Fn10157(m, b+448, b+64, 111656, 3795936)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*float64)(unsafe.Add(a, uint32(b)+448))
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if y != 1 {
		goto m
	}
	e = base.B2i32(x == 1) & base.F64_eq(C, B)
f:
	d = base.F64_convert_i32_s(e)
	goto b
g:
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	q = 4637581716284768256
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	K = Fn10154(m, b+368, b+352)
	a = m.M
	if K != 0 {
		goto d
	}
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	s = 4642014947167961088
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	L = Fn10154(m, b+336, b+320)
	a = m.M
	if L != 0 {
		goto l
	}
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	u = 4640924231633207296
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	N = Fn10154(m, b+256, b+240)
	a = m.M
	if N == 0 {
		goto n
	}
	d = float64(1)
	goto b
i:
	h = base.I32_trunc_sat_f64_u(g)
	c = base.I32_wrap_i64(o)
	I = base.B2i32(c != 1)
	if c != 1 {
		goto o
	}
	if h == 108 {
		goto c
	}
o:
	if c != 1 {
		goto p
	}
	if h == 132 {
		goto c
	}
p:
	J = base.B2i32(c != 1)
	if c != 1 {
		goto q
	}
	if h == 17 {
		goto d
	}
q:
	if c != 1 {
		goto g
	}
	if h == 130 {
		goto d
	}
	goto g
n:
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	w = 4640431650423963648
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	O = Fn10154(m, b+224, b+208)
	a = m.M
	if O != 0 {
		goto k
	}
	d = float64(0)
	goto b
m:
	k = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto r
	}
	if k&-129 == 67 {
		aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
		al = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = al
		am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
		Q = Fn10130(m, b+16, b)
		a = m.M
		e = Q
		goto f
	}
r:
	if i != k {
		e = 0
		goto f
	}
	if i == 4 {
		an = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
		R = Fn10146(m, b+48, b+32)
		a = m.M
		e = base.B2i32(R == 0)
		goto f
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(B))
	goto f
j:
	l = base.I32_wrap_i64(z)
	j = base.I32_wrap_i64(A)
	if j&-129 != 67 {
		goto s
	}
	if l&-129 == 67 {
		aF = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
		aH = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
		aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
		X = Fn10130(m, b+96, b+80)
		a = m.M
		f = X
		goto e
	}
s:
	if j != l {
		f = 0
		goto e
	}
	if j == 4 {
		aJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
		aK = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
		aL = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = aL
		aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
		Y = Fn10146(m, b+128, b+112)
		a = m.M
		f = base.B2i32(Y == 0)
		goto e
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(D))
	goto e
}
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 289464)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3247080)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, e, d, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R int32
	var c, f, g, S, T, U, V, W, X, h, Y, Z, aa, ab, i, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, j, an, ao, ap, aq, ar int64
	var as, at, k, l, n, o, au, av, aw, ax, p, q, ay, az, aA, aB int64
	var r, s, t, u, aC, aD, v int64
	var aE, aF, aG, aH, aI float64
	w = m.G0
	b = w - 2560
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = z + e
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aE
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	aF = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aF
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = T
	Fn10157(m, b+480, b+336, 711600, 5441640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	Fn10157(m, b+464, b+320, 111736, 5441712)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if C != 7 {
		goto c
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4693342142817370112
d:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Z
g:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4687710100662517760
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ac
	aI = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4676925540861476864
	Fn10143(m, b+448, 3, b+384)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	Fn9870(m, b+2544, b+272, b+256, b+240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ak
	Fn10157(m, b+2544, b+224, 711616, 5441856)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = Fn10113(m, H+7263, e)
	a = m.M
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(I)
	an = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	Fn9870(m, b+2544, b+208, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn10157(m, b+2544, b+160, 711600, 5442288)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	n = 4694360084426260480
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn9870(m, b+2544, b+144, b+128, b+112)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	Fn10157(m, b+2544, b+96, 127048, 5453520)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn7118(m, b+2544, O, b+80, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+2544, b+48, 711600, 5453592)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	t = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	Fn9870(m, b+2544, b+32, b+16, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2560
		return
	}
a:
	return
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	Fn9072(m, b+432, b+288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
c:
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn10157(m, b+2544, b+304, 111736, 5441784)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = aH
	if h&4294967167 != 67 {
		goto h
	}
	goto d
	goto d
}
func Fn7263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, R, S, T, U, V, W, X, Y, Z, l, d int32
	var e, aa, f, g, ab, n, o, p, ac, ad int32
	var c, q, ae, af, r, ag, ah, s, t, ai, aj, ak, al, h, am, an int64
	var ao, u, v, ap, aq, i, ar, as, at, w, x, au, av, j, aw, ax int64
	var ay, y, z, az, aA, k, aB, aC, aD, aE, aF, aG, aH, A, B, aI int64
	var aJ int64
	var C, D, E, F, G, H, I, J, K, L, aK, aL float64
	N = m.G0
	b = N - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+464)) < 131073 {
		goto g
	}
	Fn8678(m, b+464)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	Fn9906(m, b+448, b+272, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(r+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+448))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
h:
	h = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	am = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = am
	if 1 < uint64(h+-1) {
		goto p
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+448))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto c
	}
i:
	i = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	if 1 < uint64(i+-1) {
		goto q
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+432))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) != 1 {
		goto d
	}
j:
	j = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	aw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	if 1 < uint64(j+-1) {
		goto r
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+416))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto e
	}
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	if 1 < uint64(k+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+400))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto f
	}
l:
	m.G0 = b + 2512
	return
a:
	return
b:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	t = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ai
	Fn9906(m, b+432, b+224, b+208)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	goto h
o:
	if r == 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	R = Fn10003(m, b+240)
	a = m.M
	if R != 0 {
		goto h
	}
	goto b
c:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	Fn9906(m, b+432, b+176, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
p:
	if h == 0 {
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	T = Fn10003(m, b+192)
	a = m.M
	if T != 0 {
		goto i
	}
	goto c
d:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	x = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn9906(m, b+416, b+128, b+112)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
q:
	if i == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = at
	V = Fn10003(m, b+144)
	a = m.M
	if V != 0 {
		goto j
	}
	goto d
e:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	z = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn9906(m, b+400, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
r:
	if j == 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	X = Fn10003(m, b+96)
	a = m.M
	if X != 0 {
		goto k
	}
	goto e
f:
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE == 7 {
		goto t
	}
	e = l
u:
	if e == 0 {
		f = l
		goto v
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aa
v:
	if f == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[43])))
	if int32(uint32(g)>>16) != f {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + ab
	o = g & 65535
	p = o << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aL = *(*float64)(unsafe.Add(a, uint32(n+p+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aL
n:
	A = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn9881(m, l0, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
s:
	if k == 0 {
		goto f
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	Z = Fn10003(m, b+48)
	a = m.M
	if Z != 0 {
		goto l
	}
	goto f
t:
	e = base.I32_trunc_sat_f64_u(aK)
	goto u
m:
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9162(m, b+288, b+32, 268824, 3486048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn7392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 310472)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3645672)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn7541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, o, e, J, K, L, f, g, N, O, P, Q, l int32
	var d, p, R, S, T, U int32
	var c, n, V, h, q, W, X, Y, i, Z, aa, ab, ac, ad, ae, r int64
	var af, s, ag, ah, t, ai, aj, ak, al, u, am, an, ao, v, ap, aq int64
	var ar, j, w, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, z, aM, A, B, C, D, E, F, aN, aO float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == c {
		goto e
	}
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	aI = *(*float64)(unsafe.Add(a, uint32(e)+72))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn9870(m, b+464, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+416, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = o
	z = aK
	r = ad
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	g = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
a:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	aN = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	l = 2
	Fn9120(m, b+448, l)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if p != 0 {
		goto k
	}
	R = Fn10115(m, 536752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9394(m, b+416, b+160, 2326920, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9933(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	Fn9120(m, b+480, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	f = L
	z = aL
	r = ae
	goto i
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto m
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
	goto a
j:
	if s == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	N = Fn10003(m, b+224)
	a = m.M
	if N != 0 {
		goto a
	}
	goto c
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+496, b+192, 96784, 4462584)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto a
	}
	goto f
n:
	if t == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	O = Fn10003(m, b+208)
	a = m.M
	if O == 0 {
		goto a
	}
	goto g
o:
	if u == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q != 0 {
		goto f
	}
	goto a
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
}
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, o, e, J, K, L, f, g, N, O, P, Q, l int32
	var d, p, R, S, T, U int32
	var c, n, V, h, q, W, X, Y, i, Z, aa, ab, ac, ad, ae, r int64
	var af, s, ag, ah, t, ai, aj, ak, al, u, am, an, ao, v, ap, aq int64
	var ar, j, w, x, as, at, au, av, aw, ax, ay, az, aA, aB, aC, k int64
	var aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, z, aM, A, B, C, D, E, F, aN, aO float64
	G = m.G0
	b = G - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+528)) < 131073 {
		goto d
	}
	Fn8678(m, b+528)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n == c {
		goto e
	}
	if n != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	aI = *(*float64)(unsafe.Add(a, uint32(e)+152))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(e)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aI
	q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	W = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Fn9870(m, b+464, b+320, b+304, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn9870(m, b+416, b+272, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+416))
	f = o
	z = aK
	r = ad
i:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = z
	g = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(g)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	aM = *(*float64)(unsafe.Add(a, uint32(g)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(s+-1) {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto c
	}
a:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	aN = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aN
	l = 2
	Fn9120(m, b+448, l)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if p != 0 {
		goto k
	}
	R = Fn10115(m, 715256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(R)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ap = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	Fn9394(m, b+416, b+160, 2472936, b+144)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	w = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	as = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9933(m, b+416, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = az
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	aD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2576
		return
	}
b:
	return
e:
	Fn9120(m, b+480, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	f = L
	z = aL
	r = ae
	goto i
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aB
	goto m
c:
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(t+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto g
	}
	goto a
j:
	if s == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	N = Fn10003(m, b+224)
	a = m.M
	if N != 0 {
		goto a
	}
	goto c
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = al
	Fn10157(m, b+496, b+192, 96784, 5465256)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto o
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto a
	}
	goto f
n:
	if t == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aj
	O = Fn10003(m, b+208)
	a = m.M
	if O == 0 {
		goto a
	}
	goto g
o:
	if u == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	Q = Fn10003(m, b+176)
	a = m.M
	if Q != 0 {
		goto f
	}
	goto a
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto l
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, Q, R, o, p, S, y, T, i, j, q, U, k, r int32
	var s, c, z, V, W, A, X, Y, Z, aa, ab, B, ac, g, ad, ae int32
	var af, ag, ah, ai, aj, ak int32
	var d, al, am, l, C, D, an, ao, ap, aq, e, ar, t, E, as, at int64
	var u, au, av, v, f, F, G, aw, ax, h, ay, H, az, aA, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, I int64
	var J, aR, aS, K, aT, w, x, L, N, n, aU float64
	O = m.G0
	b = O - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+400)) < 131073 {
		goto g
	}
	Fn8678(m, b+400)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn10157(m, b+384, b+240, 621912, 6110592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if l == 0 {
		goto m
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	o = base.I32_trunc_sat_f64_u(J)
	if l != 7 {
		goto h
	}
	if o != 0 {
		goto h
	}
m:
	p = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S+y))) = p
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	i = y
	j = p
	q = 1
i:
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	r = k + i
	s = k + j
	c = U
j:
	if q == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z <= c {
		goto c
	}
	if uint32(z) <= uint32(c) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(V) <= uint32(c) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+W+c<<3)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto o
	}
	u = 1
	w = base.F64_reinterpret_i64(e)
k:
	g = c + 1
	h = u
	n = w
d:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn10157(m, b+288, b+128, 139696, 6110664)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aU
	H = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	ae = Fn10129(m, b+112, 624016, 6)
	a = m.M
	if ae != 0 {
		goto l
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	af = Fn10129(m, b+96, 624264, 12)
	a = m.M
	if af != 0 {
		goto l
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	ag = Fn10129(m, b+80, 624280, 12)
	a = m.M
	if ag == 0 {
		c = g
		goto j
	}
l:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn10157(m, b+320, b+64, 593312, 6110736)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	Fn10157(m, b+304, b+48, 268376, 6110808)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	Fn9870(m, b+288, b+32, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		c = g
		goto j
	}
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = J
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	if base.I32_wrap_i64(l) == 72 {
		i = o
		j = 0
		q = 1
		goto i
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	Fn9115(m, b+368, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	Fn10116(m, b+208)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = o
	j = base.I32_trunc_sat_f64_u(aR)
	q = 0
	goto i
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if aO != 0 {
		goto p
	}
	if j == 0 {
		goto q
	}
p:
	Fn10117(m)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn9116(m, b+288, b+160)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2448
	return
n:
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn9207(m, b+288, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+296))
	x = *(*float64)(unsafe.Add(a, uint32(b)+288))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(Z) < 3 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aa) <= 2 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = *(*int64)(unsafe.Add(a, uint32(k+ab)+16))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(G+-1) {
		goto s
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+256))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		g = c
		h = v
		n = x
		goto d
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(i)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	as = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	Fn9424(m, b+288, b+144, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
	u = at
	w = aT
	goto k
o:
	if e&4398046511104 == 0 {
		goto t
	}
	A = b + 288
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = ar
	K = aS
u:
	if base.I32_wrap_i64(t) != 0 {
		u = t
		w = K
		goto k
	}
	goto b
t:
	t = int64(uint64(e)>>43) & 255
	K = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto u
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	goto f
r:
	if f&4398046511104 != 0 {
		B = b + 256
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
s:
	if G == 0 {
		g = c
		h = v
		n = x
		goto d
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ac = Fn10003(m, b+176)
	a = m.M
	if ac != 0 {
		goto c
	}
	g = c
	h = v
	n = x
	goto d
}
func Fn8132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, n, c, e, I, f, i, J, o, p, q, K, L int32
	var r, g, N, h, j, O, s, t, u, P, Q, v, R, S, T, U int32
	var V, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, k, l, w, x, ag, ah, ai, aj, ak int64
	var al, y, z, am, an, A, ao, ap, aq, B, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, aU, C int64
	var aV, aW, aX, aY, aZ, D, E float64
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ac == 7 {
		goto h
	}
	e = n
i:
	if e == 0 {
		f = n
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	o = c + J
	p = i & 65535
	q = p << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	aW = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aW
k:
	k = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	w = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = w
	Fn9870(m, b+400, b+336, b+320, b+304)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	aX = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 7 {
		goto l
	}
	g = r
m:
	if g == 0 {
		h = r
		goto n
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = N
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	s = c + O
	t = j & 65535
	u = t << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	aY = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aY
o:
	y = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = an
	Fn9881(m, b+400, b+272, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = c + l1
	aZ = *(*float64)(unsafe.Add(a, uint32(v)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aZ
	A = int64(*(*uint8)(unsafe.Add(a, uint32(v)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn10157(m, b+448, b+240, 99776, 3921288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if S != 6 {
		goto p
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	Fn8778(m, b+368, b+144)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(B+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+368))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9870(m, b+400, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
s:
	m.G0 = b + 2544
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(aV)
	goto i
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = af
	Fn9162(m, b+400, b+352, 444072, 3921144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(aX)
	goto m
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = al
	Fn9162(m, b+400, b+288, 444040, 3921216)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	Fn10157(m, b+416, b+224, 96720, 6223848)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn9876(m, b+400, b+208, b+192, b+176, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
e:
	at = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	Fn10157(m, b+432, b+112, 96720, 3921360)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn9876(m, b+400, b+96, b+80, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
q:
	if B == 0 {
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	T = Fn10003(m, b+128)
	a = m.M
	if T == 0 {
		goto f
	}
	goto e
r:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto s
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 269192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 3092352)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893680)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6098136)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, q, c, d, W, e, l, X, r, s, t, Y, Z int32
	var u, f, aa, g, n, ab, v, w, x, ac, ad, y, h, ae, i, o int32
	var af, z, A, B, ag, ah, ai, C, j, aj, k, p, ak, D, E, F int32
	var al, am, an int32
	var G, ao, ap, aq, ar, H, I, J, K, as, at, au, av, aw, ax, L int64
	var N, O, P, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, aT, aU, aV, aW, aX, S int64
	var aY, aZ, a0, a1, a2, a3, a4, a5 float64
	T = m.G0
	b = T - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = G
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto g
	}
	d = q
h:
	if d == 0 {
		e = q
		goto i
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = W
i:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[48])))
	if int32(uint32(l)>>16) != e {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + X
	s = l & 65535
	t = s << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aZ = *(*float64)(unsafe.Add(a, uint32(r+t+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aZ
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	J = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	Fn9870(m, b+304, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto k
	}
	f = u
l:
	if f == 0 {
		g = u
		goto m
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aa
m:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[49])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + ab
	w = n & 65535
	x = w << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	a1 = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a1
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	O = 4687717797243912192
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	Fn9870(m, b+304, b+176, b+160, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	a2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto o
	}
	h = y
p:
	if h == 0 {
		i = y
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ae
q:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[50])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + af
	A = o & 65535
	B = A << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aB
	a3 = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a3
r:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	Fn10157(m, b+320, b+112, 141216, 3977808)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn9870(m, b+304, b+96, b+80, b+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 0
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto s
	}
	j = C
t:
	if j == 0 {
		k = C
		goto u
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aj
u:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[51])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	D = c + ak
	E = p & 65535
	F = E << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	a5 = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = a5
v:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn9870(m, b+304, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an == 0 {
		goto w
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
x:
	m.G0 = b + 2400
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(aY)
	goto h
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn9162(m, b+304, b+256, 444056, 3977592)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(a0)
	goto l
d:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	Fn9162(m, b+304, b+192, 241168, 3977664)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto n
o:
	h = base.I32_trunc_sat_f64_u(a2)
	goto p
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	Fn9162(m, b+304, b+128, 443768, 3977736)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
s:
	j = base.I32_trunc_sat_f64_u(a4)
	goto t
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	Fn9162(m, b+304, b+48, 444336, 3977880)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto v
w:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto x
}
func Fn8624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, i, j, k, l, D int32
	var E, F, G, H, I, J, K, L, N, O, P int32
	var c, Q, R, S, T, f, U, V, W, X, g, Y, Z, aa, ab, d int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, n, am, an, ao, ap, aq int64
	var o, ar, as, at, au, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, p int64
	var aQ, q, h, r, aR, aS, s, aT, aU float64
	t = m.G0
	b = t - 2624
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+560)) < 131073 {
		goto d
	}
	Fn8678(m, b+560)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	Fn10157(m, b+544, b+384, 710344, 5592408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if x != 72 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	z = *(*int32)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(aQ))))
	h = base.F64_convert_i32_u(z)
i:
	r = float64(0)
	if base.F64_gt(h, r)|base.F64_lt(h, r) == 1 {
		goto e
	}
b:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	Fn10157(m, b+2608, b+176, 3152, 5592624)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	if base.I32_wrap_i64(o) != 0 {
		goto f
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(aT) != 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn8774(m, b+2608, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.F64_eq(aU, float64(0)) != 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn10157(m, b+512, b+48, 3152, 5592696)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	Fn9873(m, b+2608, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2624
	return
a:
	return
g:
	Fn10017(m, 42, 97192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Fn10157(m, b+528, b+336, 710344, 5592480)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Y
	if g == 0 {
		goto g
	}
	if g != 7 {
		goto j
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(aR) == 0 {
		goto g
	}
j:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+k))) = i
	l = j + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	aS = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aS
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	Fn10157(m, b+480, b+320, 710344, 5592552)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	s = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = s
	ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	Fn9876(m, b+448, b+304, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	Fn9212(m, b+2608, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = s
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	Fn9899(m, b+2608, b+208, b+192)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	if f == 0 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	B = Fn10003(m, b+352)
	a = m.M
	if B == 0 {
		goto b
	}
	goto e
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	Fn9872(m, b+2608, b+368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = q
	if 1 < uint64(f+-1) {
		goto k
	}
	h = q
	goto i
f:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	Fn10157(m, b+2608, b+160, 3152, 5592768)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn10157(m, b+496, b+144, 3152, 5592840)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	Fn9873(m, b+2608, b+128, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, N, j, O, k, P, e, f, Q, c, l, R int32
	var S, T, U, V, g, n, o, h, W, X, Y, p, Z, q, i, aa int32
	var ab, ac, ad, ae, af int32
	var d, r, ag, ah, ai, aj, s, ak, al, am, an, ao, ap, aq, ar, as int64
	var t, at, au, av, aw, u, ax, ay, az, aA, aB, v, w, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, x, y, aO, aP, aQ, aR, aS int64
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var z, A, B, a6, C, D, a7, E, F, G, H float64
	I = m.G0
	b = I - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+512)) < 131073 {
		goto f
	}
	Fn8678(m, b+512)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(r+-1) {
		goto l
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 893776)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn8752(m, b+496, b+336)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+k))) = j
	B = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = B
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	Fn9212(m, b+432, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	e = b + 416
	f = b + 288
	Q = m.G0
	c = Q - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 6 {
		goto m
	}
	if l != 33 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, e, c)
	a = m.M
i:
	m.G0 = c + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(t+-1) {
		goto o
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+416))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if r == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ah
	L = Fn10003(m, b+352)
	a = m.M
	if L == 0 {
		goto h
	}
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(a6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto i
j:
	av = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = B
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Fn9894(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if g < 6 {
		goto b
	}
	if g&2147483519 == 67 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	n = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != n) == n {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	F = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w != 1 {
		goto p
	}
	if v != 1 {
		goto d
	}
	if base.F64_ne(F, E) != 0 {
		goto d
	}
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b + 2560
	return
o:
	if t == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	U = Fn10003(m, b+272)
	a = m.M
	if U == 0 {
		goto k
	}
	goto j
d:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	Fn10157(m, b+464, b+128, 376, 6100440)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = g + -6
	if 27 < uint32(p) {
		goto e
	}
	if int32(1)<<(uint(p)%32)&134217731 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn8763(m, b+384, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	H = *(*float64)(unsafe.Add(a, uint32(b)+464))
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if y != 1 {
		goto q
	}
	if x != 1 {
		goto c
	}
	if base.F64_eq(G, H) != 0 {
		goto e
	}
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
	goto b
p:
	o = base.I32_wrap_i64(v)
	h = base.I32_wrap_i64(w)
	if h&-129 != 67 {
		goto r
	}
	if o&-129 == 67 {
		goto s
	}
r:
	if h != o {
		goto d
	}
	if h != 4 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	W = Fn10146(m, b+192, b+176)
	a = m.M
	if W != 0 {
		goto d
	}
	goto b
s:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	X = Fn10130(m, b+160, b+144)
	a = m.M
	if X != 0 {
		goto b
	}
	goto d
t:
	if base.I32_trunc_sat_f64_u(F) != base.I32_trunc_sat_f64_u(E) {
		goto d
	}
	goto b
e:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn8763(m, b+368, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9299(m, b+432, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
q:
	q = base.I32_wrap_i64(x)
	i = base.I32_wrap_i64(y)
	if i&-129 != 67 {
		goto u
	}
	if q&-129 == 67 {
		goto v
	}
u:
	if i != q {
		goto c
	}
	if i != 4 {
		goto w
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	aa = Fn10146(m, b+96, b+80)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto c
v:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	ab = Fn10130(m, b+64, b+48)
	a = m.M
	if ab == 0 {
		goto c
	}
	goto e
w:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto c
	goto c
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, x, S, y, aS, e, f, b, l, T, U, j, V, g, h float64
	var n float64
	var W, X, o, Y, z, Z, aa, ab, A, B, ac, aT, ad, C, aU, ae int32
	var af, p, ag, ah, D, q, E, aV, ai, r, F, aj, ak, al, s, am int32
	var an, ao, ap, G, t, u, aq, ar, H, as, at, v, au, av, aw, ax int32
	var ay, az, aA, aW, aB, aC int32
	var k, I, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, J, K int64
	var L, N, aO, aP, O, P, w, Q, aQ, R, aR int64
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	o = base.I32_trunc_sat_f64_s(c)
n:
	if o < 10 {
		x = float64(1)
		goto o
	}
	Y = o
	z = 1
p:
	Z = z + 1
	d = base.F64_trunc(base.F64_div(base.F64_convert_i32_u(Y), float64(10)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	A = base.I32_trunc_sat_f64_s(d)
q:
	if Z < z {
		goto r
	}
	B = Z
s:
	if 9 < A {
		Y = A
		z = B
		goto p
	}
	x = base.F64_convert_i32_s(B)
o:
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(S, x) != 0 {
		goto t
	}
	y = S
u:
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	ac = base.I32_trunc_sat_f64_u(aS)
	aT = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ad + ac
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	e = base.F64_add(base.F64_convert_i32_u(ac), base.F64_convert_i32_s(aU))
	if base.F64_gt(e, float64(-2.147483649e+09)) == aT {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
v:
	f = base.F64_add(y, base.F64_convert_i32_s(p))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	D = base.I32_trunc_sat_f64_s(f)
w:
	if D <= p {
		goto x
	}
	q = o
	E = D
y:
	b = base.F64_convert_i32_s(q)
	if q < 1 {
		goto z
	}
	aV = base.I32_rem_u_s(q, int32(10))
	V = base.F64_convert_i32_u(aV)
A:
	g = base.F64_add(V, float64(48))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	aw = base.I32_trunc_sat_f64_s(g)
B:
	*(*uint8)(unsafe.Add(a, uint32(ad+3+E))) = uint8(aw)
	h = base.F64_trunc(base.F64_div(b, float64(10)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	az = base.I32_trunc_sat_f64_s(h)
C:
	aA = E + -1
	if p < aA {
		q = az
		E = aA
		goto y
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	n = base.F64_add(y, base.F64_convert_i32_s(aW))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto h
	}
	aC = base.I32_trunc_sat_f64_u(n)
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	return 1
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto E
	}
	W = 2147483647
F:
	if base.F64_ne(c, c) != 0 {
		goto G
	}
	X = W
H:
	o = X
	goto n
E:
	W = -2147483648
	goto F
G:
	X = 0
	goto H
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto I
	}
	aa = 2147483647
J:
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	ab = aa
L:
	A = ab
	goto q
I:
	aa = -2147483648
	goto J
K:
	ab = 0
	goto L
r:
	B = 2147483647
	goto s
t:
	y = x
	goto u
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto M
	}
	ae = 2147483647
N:
	if base.F64_ne(e, e) != 0 {
		goto O
	}
	af = ae
P:
	p = af
	goto v
M:
	ae = -2147483648
	goto N
O:
	af = 0
	goto P
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Q
	}
	ag = 2147483647
R:
	if base.F64_ne(f, f) != 0 {
		goto S
	}
	ah = ag
T:
	D = ah
	goto w
Q:
	ag = -2147483648
	goto R
S:
	ah = 0
	goto T
z:
	l = float64(10)
	k = base.I64_reinterpret_f64(l)
	I = k << 1
	if I == 0 {
		goto i
	}
	if base.F64_ne(l, l) != 0 {
		goto i
	}
	i = base.I64_reinterpret_f64(b)
	ai = 2047
	r = base.I32_wrap_i64(int64(uint64(i)>>52)) & ai
	if r != ai {
		goto U
	}
i:
	T = base.F64_mul(b, l)
	j = base.F64_div(T, T)
a:
	V = j
	goto A
U:
	aD = i << 1
	if uint64(I) < uint64(aD) {
		goto V
	}
	if aD == I {
		goto W
	}
	U = b
X:
	j = U
	goto a
V:
	F = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if r != 0 {
		goto Y
	}
	aj = 0
	aE = i << 12
	if aE < 0 {
		s = aj
		goto Z
	}
	aF = aE
	ak = aj
aa:
	al = ak + -1
	aG = aF << 1
	if -1 < aG {
		aF = aG
		ak = al
		goto aa
	}
	s = al
Z:
	aH = i << (uint(base.I64_extend_i32_u(1-s)) % 64)
	if F != 0 {
		aJ = aH
		am = s
		goto j
	}
	aK = aH
	an = s
ab:
	aL = k << 12
	if 0 <= aL {
		goto ac
	}
	G = 0
ad:
	J = k << (uint(base.I64_extend_i32_u(1-G)) % 64)
	K = aK
	t = an
	u = G
ae:
	if t <= u {
		O = K
		H = t
		goto k
	}
	L = K
	aq = t
af:
	N = L - J
	if N <= -1 {
		aO = L
		goto l
	}
	if N != 0 {
		aO = N
		goto l
	}
	j = base.F64_mul(b, float64(0))
	goto a
W:
	U = base.F64_mul(b, float64(0))
	goto X
j:
	J = k&4503599627370495 | 4503599627370496
	K = aJ
	t = am
	u = F
	goto ae
Y:
	aI = i&4503599627370495 | 4503599627370496
	if F == 0 {
		aK = aI
		an = r
		goto ab
	}
	aJ = aI
	am = r
	goto j
ac:
	aM = aL
	ao = 0
ag:
	ap = ao + -1
	aN = aM << 1
	if -1 < aN {
		aM = aN
		ao = ap
		goto ag
	}
	G = ap
	goto ad
k:
	P = O - J
	if P <= -1 {
		w = O
		goto m
	}
	if P != 0 {
		w = P
		goto m
	}
	j = base.F64_mul(b, float64(0))
	goto a
ah:
	O = aP
	H = u
	goto k
l:
	aP = aO << 1
	ar = aq + -1
	if u < ar {
		L = aP
		aq = ar
		goto af
	}
	goto ah
m:
	if 4503599627370495 < uint64(w) {
		R = w
		v = H
		goto ai
	}
	Q = w
	as = H
aj:
	at = as + -1
	aQ = Q << 1
	if uint64(Q) < 2251799813685248 {
		Q = aQ
		as = at
		goto aj
	}
	R = aQ
	v = at
ai:
	if v <= 0 {
		goto ak
	}
	aR = R + -4503599627370496 | base.I64_extend_i32_u(v)<<52
al:
	j = base.F64_reinterpret_i64(aR | i&int64(-9223372036854775807-1))
	goto a
ak:
	aR = int64(uint64(R) >> (uint(base.I64_extend_i32_u(1-v)) % 64))
	goto al
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto am
	}
	au = 2147483647
an:
	if base.F64_ne(g, g) != 0 {
		goto ao
	}
	av = au
ap:
	aw = av
	goto B
am:
	au = -2147483648
	goto an
ao:
	av = 0
	goto ap
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aq
	}
	ax = 2147483647
ar:
	if base.F64_ne(h, h) != 0 {
		goto as
	}
	ay = ax
at:
	az = ay
	goto C
aq:
	ax = -2147483648
	goto ar
as:
	ay = 0
	goto at
h:
	if base.F64_gt(n, float64(0)) != 0 {
		goto au
	}
	aB = 0
av:
	aC = aB
	goto D
au:
	aB = -1
	goto av
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, n, ae, af, ag, ah, o, ai, aj, ak, al, p, am, an, ao, ap int64
	var aq, ar, as, at, au, av, A, f, aw, ax int64
	var ay, b, q, az, aA, B, aB, aC, C, D, aD, aE, E, aF, aG, aH int32
	var aI, aJ, aK int32
	var r, aL, aM, F, G, H, s, aN, aO, I, J, K, t, aP, aQ, L float64
	var N, O, P, aR, aS, c, u, Q, R, g, aT, aU, d, v, S, T float64
	var h, aV, aW, e, w, U, V, k, W, X, l, Y, x, Z, i, aa float64
	var ab, ac, y, ad, aX, z float64
	j = 0
	ay = m.G0
	b = ay - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	q = 1
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(n) != q {
		B = q
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	if n != 1 {
		goto g
	}
	F = r
	G = r
h:
	H = base.F64_sub(G, F)
	B = base.F64_ne(H, H)
f:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 1 {
		C = q
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	if o != 1 {
		goto j
	}
	I = s
	J = s
k:
	K = base.F64_sub(J, I)
	C = base.F64_ne(K, K)
i:
	D = 1
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(p) != D {
		E = D
		goto l
	}
	t = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	if p != 1 {
		goto m
	}
	L = t
	N = t
n:
	O = base.F64_sub(N, L)
	E = base.F64_ne(O, O)
l:
	P = math.Float64frombits(uint64(0x7ff8000000000000))
	if C|B|E != 0 {
		z = P
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF != 1 {
		goto o
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aR
p:
	u = float64(0)
	if base.F64_gt(c, u)|base.F64_lt(c, u) != 1 {
		g = u
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
	g = c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH != 1 {
		goto r
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = aT
s:
	v = float64(0)
	if base.F64_gt(d, v)|base.F64_lt(d, v) != 1 {
		h = v
		goto c
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	h = d
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ != 1 {
		goto u
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = aV
v:
	w = float64(0)
	if base.F64_gt(e, w)|base.F64_lt(e, w) != 1 {
		k = w
		goto d
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	k = e
d:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	W = base.F64_div(h, float64(12))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	X = base.F64_floor(W)
	l = base.F64_add(g, X)
	Y = base.F64_sub(l, l)
	if base.F64_ne(Y, Y) != 0 {
		z = P
		goto e
	}
	x = base.F64_add(h, base.F64_mul(X, float64(-12)))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = x
	if base.F64_gt(x, float64(1)) != 0 {
		goto x
	}
	Z = float64(10)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Z
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	aw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn10147(m, b+240, b+16, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	if base.F64_le(x, float64(1)) != 0 {
		goto z
	}
	i = l
A:
	if base.F64_ge(i, float64(0)) != 0 {
		goto B
	}
	aa = base.F64_add(i, float64(-399))
C:
	ab = float64(400)
	ac = base.F64_trunc(base.F64_div(aa, ab))
	y = base.F64_sub(i, base.F64_mul(ac, ab))
	ad = base.F64_mul(y, float64(0.25))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ad
	aX = *(*float64)(unsafe.Add(a, uint32(b)+240))
	z = base.F64_add(base.F64_add(k, base.F64_add(base.F64_add(base.F64_mul(ac, float64(146097)), base.F64_add(base.F64_trunc(base.F64_div(base.F64_add(base.F64_mul(aX, float64(153)), float64(2)), float64(5))), base.F64_sub(base.F64_add(base.F64_mul(y, float64(365)), base.F64_trunc(ad)), base.F64_trunc(base.F64_div(y, float64(100)))))), float64(-719468))), float64(-1))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 256
	return
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	Fn9067(m, b+240, b+160)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	aL = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn9067(m, b+224, b+144)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aM = *(*float64)(unsafe.Add(a, uint32(b)+224))
		F = aM
		G = aL
		goto h
	}
a:
	return
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn9067(m, b+240, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	aN = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn9067(m, b+224, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = aO
	J = aN
	goto k
m:
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	Fn9067(m, b+240, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aP = *(*float64)(unsafe.Add(a, uint32(b)+240))
	Fn9067(m, b+224, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+224))
	L = aQ
	N = aP
	goto n
o:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	Fn9062(m, b+240, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = aS
	goto p
q:
	Q = float64(0)
	R = base.F64_trunc(c)
	if base.F64_eq(R, Q) != 0 {
		g = Q
		goto b
	}
	g = R
	goto b
r:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn9062(m, b+240, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+240))
	d = aU
	goto s
t:
	S = float64(0)
	T = base.F64_trunc(d)
	if base.F64_eq(T, S) != 0 {
		h = S
		goto c
	}
	h = T
	goto c
u:
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn9062(m, b+240, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+240))
	e = aW
	goto v
w:
	U = float64(0)
	V = base.F64_trunc(e)
	if base.F64_eq(V, U) != 0 {
		k = U
		goto d
	}
	k = V
	goto d
x:
	Z = float64(-2)
	goto y
z:
	i = base.F64_add(l, float64(-1))
	goto A
B:
	aa = i
	goto C
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var du, D, E, by, dv, bz, Y, aA, bA, bB, bC, Z, bD, bE, bF, bG int32
	var aB, aa, ab, bH, bI, aC, bJ, bK, ac, bL, bM, aD, bN, bO, bP, c int32
	var aE, f, dw, bQ, bR, dx, g, F, dy, dz, dA, aF, dB, ad, aG, h int32
	var dC, dD, dE, dF, dG, aH, dH, dI, dJ, dK, bS, ae, aI, i, dL, dM int32
	var dN, dO, dP, j, G, dQ, dR, dS, aJ, dT, af, aK, k, dU, dV, dW int32
	var dX, dY, aL, dZ, d0, d1, d2, H, bT, aM, bU, bV, bW, aN, bX, I int32
	var d3, bY, ag, aO, bZ, b0, b1, ah, b2, b3, b4, b5, aP, ai, aj, b6 int32
	var b7, aQ, b8, b9, ak, ca, cb, cc, l, d4, cd, ce, d5, n, J, d6 int32
	var d7, d8, aR, d9, al, aS, o, ea, eb, ec, ed, ee, aT, ef, eg, eh int32
	var ei, cf, am, aU, p, ej, ek, el, em, en, q, K, eo, ep, eq, aV int32
	var er, an, aW, r, es, et, eu, ev, ew, aX, ex, ey, ez, eA, L, cg int32
	var aY, ch, ci, cj, ao, ck, N, s, eB, cl, cm, eC, t, O, eD, eE int32
	var eF, aZ, eG, ap, a0, u, eH, eI, eJ, eK, eL, a1, eM, eN, eO, eP int32
	var cn, aq, a2, v, eQ, eR, eS, eT, eU, w, P, eV, eW, eX, a3, eY int32
	var ar, a4, x, eZ, e0, e1, e2, e3, a5, e4, e5, e6, e7, Q, co, a6 int32
	var cp, cq, cr, a7, cs, ct, e8, e9, fa, fb, cu, cv, cw, cx, cy, fc int32
	var fd, fe, cz, cA, cB, a8, a9, cC, ba, cD, ff, cE, cF, bb, R, bc int32
	var d, fg, cG, cH, fh, cI, as, bd, y, fi, fj, fk, fl, fm, S, cJ int32
	var be, cK, cL, at, cM, bf, au, cN, cO, av, T int32
	var b, aw, cP, cQ, U, e, z, ax, cR, cS, V, cT, A, fn, fo float64
	var W, bg, B, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, bh, bi int64
	var bj, bk, c5, c6, bl, bm, ay, bn, c7, bo, c8, fp, fq, c9, fr, fs int64
	var ft, fu, da, fv, fw, X, bp, C, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, bq, br, bs, bt, dm, dn, bu, bv, az, bw, do, bx, dp int64
	var fx, fy, dq, fz, fA, fB, fC, dr, fD, fE, fF, fG, ds, fH, fI, fJ int64
	var fK, dt, fL, fM, fN, fO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dz, dH, dK, dR, dZ, d2, d7, ef, ei, ep, ex, eA, eE, eM, eP, eW
	_, _, _, _ = e4, e7, e8, fb
	du = m.G0
	D = du - 16
	m.G0 = D
	E = l1 + -44032
	if 11171 < uint32(E) {
		goto I
	}
	b = base.F64_convert_i32_u(E)
	by = base.B2i32(E != 0) & base.F64_eq(b, b)
	if by != 1 {
		goto J
	}
	dv = base.I32_rem_u_s(E&65535, int32(28))
	e = base.F64_convert_i32_u(dv)
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aD = base.I32_trunc_sat_f64_s(e)
L:
	z = base.F64_add(base.F64_floor(base.F64_div(b, float64(588))), float64(4352))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bP = base.I32_trunc_sat_f64_s(z)
M:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = c + l0
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if f == dw {
		goto N
	}
	aN = l0
	bX = f << 2
O:
	I = c + aN
	*(*int32)(unsafe.Add(a, uint32(I))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(I+bX)+8)) = bP << 8
	if by == 0 {
		goto P
	}
	d3 = base.I32_rem_u_s(E&65535, int32(588))
	cT = base.F64_convert_i32_u(d3)
Q:
	A = base.F64_add(base.F64_floor(base.F64_div(cT, float64(28))), float64(4449))
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto q
	}
	cc = base.I32_trunc_sat_f64_s(A)
R:
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if l == d4 {
		goto S
	}
	ao = aN
	ck = l << 2
T:
	N = c + ao
	*(*int32)(unsafe.Add(a, uint32(N))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(N+ck)+8)) = cc << 8
	if aD == 0 {
		T = ao
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	eB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if s == eB {
		goto U
	}
	a7 = ao
	cs = s << 2
V:
	ct = c + a7
	*(*int32)(unsafe.Add(a, uint32(ct))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(ct+cs)+8)) = aD<<8 + 1156864
	T = a7
a:
	m.G0 = D + 16
	return T
I:
	if l1 < 196608 {
		goto W
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	fa = *(*int32)(unsafe.Add(a, _consts[52]))
	cz = e9
	cA = fa
X:
	cB = cz + cA
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)))
	a9 = a8 >> 10
	if a9 == 0 {
		goto r
	}
	if a8&256 == 0 {
		goto Y
	}
	fo = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(fo, float64(0)) != 0 {
		goto r
	}
Y:
	if a9 < 1 {
		T = l0
		goto a
	}
	cC = l0
	ba = cB + 4
	cD = a9
Z:
	ff = *(*int32)(unsafe.Add(a, uint32(ba)))
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(D))) = fO
	cE = Fn9095(m, cC, ff, D)
	a = m.M
	cF = cD + -1
	if cF != 0 {
		cC = cE
		ba = ba + 4
		cD = cF
		goto Z
	}
	T = cE
	goto a
J:
	aw = float64(28)
	W = base.I64_reinterpret_f64(aw)
	bg = W << 1
	if bg == 0 {
		goto s
	}
	if base.F64_ne(aw, aw) != 0 {
		goto s
	}
	B = base.I64_reinterpret_f64(b)
	bz = 2047
	Y = base.I32_wrap_i64(int64(uint64(B)>>52)) & bz
	if Y != bz {
		goto aa
	}
s:
	cP = base.F64_mul(b, aw)
	U = base.F64_div(cP, cP)
b:
	e = U
	goto K
aa:
	cU = B << 1
	if uint64(bg) < uint64(cU) {
		goto ab
	}
	if cU == bg {
		goto ac
	}
	cQ = b
ad:
	U = cQ
	goto b
ab:
	aA = base.I32_wrap_i64(int64(uint64(W)>>52)) & 2047
	if Y != 0 {
		goto ae
	}
	bA = 0
	cV = B << 12
	if cV < 0 {
		Z = bA
		goto af
	}
	cW = cV
	bB = bA
ag:
	bC = bB + -1
	cX = cW << 1
	if -1 < cX {
		cW = cX
		bB = bC
		goto ag
	}
	Z = bC
af:
	cY = B << (uint(base.I64_extend_i32_u(1-Z)) % 64)
	if aA != 0 {
		c0 = cY
		bD = Z
		goto t
	}
	c1 = cY
	bE = Z
ah:
	c2 = W << 12
	if 0 <= c2 {
		goto ai
	}
	aB = 0
aj:
	bh = W << (uint(base.I64_extend_i32_u(1-aB)) % 64)
	bi = c1
	aa = bE
	ab = aB
ak:
	if aa <= ab {
		bl = bi
		aC = aa
		goto u
	}
	bj = bi
	bH = aa
al:
	bk = bj - bh
	if bk <= -1 {
		c5 = bj
		goto v
	}
	if bk != 0 {
		c5 = bk
		goto v
	}
	U = base.F64_mul(b, float64(0))
	goto b
ac:
	cQ = base.F64_mul(b, float64(0))
	goto ad
t:
	bh = W&4503599627370495 | 4503599627370496
	bi = c0
	aa = bD
	ab = aA
	goto ak
ae:
	cZ = B&4503599627370495 | 4503599627370496
	if aA == 0 {
		c1 = cZ
		bE = Y
		goto ah
	}
	c0 = cZ
	bD = Y
	goto t
ai:
	c3 = c2
	bF = 0
am:
	bG = bF + -1
	c4 = c3 << 1
	if -1 < c4 {
		c3 = c4
		bF = bG
		goto am
	}
	aB = bG
	goto aj
u:
	bm = bl - bh
	if bm <= -1 {
		ay = bl
		goto w
	}
	if bm != 0 {
		ay = bm
		goto w
	}
	U = base.F64_mul(b, float64(0))
	goto b
an:
	bl = c6
	aC = ab
	goto u
v:
	c6 = c5 << 1
	bI = bH + -1
	if ab < bI {
		bj = c6
		bH = bI
		goto al
	}
	goto an
w:
	if 4503599627370495 < uint64(ay) {
		bo = ay
		ac = aC
		goto ao
	}
	bn = ay
	bJ = aC
ap:
	bK = bJ + -1
	c7 = bn << 1
	if uint64(bn) < 2251799813685248 {
		bn = c7
		bJ = bK
		goto ap
	}
	bo = c7
	ac = bK
ao:
	if ac <= 0 {
		goto aq
	}
	c8 = bo + -4503599627370496 | base.I64_extend_i32_u(ac)<<52
ar:
	U = base.F64_reinterpret_i64(c8 | B&int64(-9223372036854775807-1))
	goto b
aq:
	c8 = int64(uint64(bo) >> (uint(base.I64_extend_i32_u(1-ac)) % 64))
	goto ar
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto as
	}
	bL = 2147483647
at:
	if base.F64_ne(e, e) != 0 {
		goto au
	}
	bM = bL
av:
	aD = bM
	goto L
as:
	bL = -2147483648
	goto at
au:
	bM = 0
	goto av
p:
	if base.F64_lt(z, float64(0)) != 0 {
		goto aw
	}
	bN = 2147483647
ax:
	if base.F64_ne(z, z) != 0 {
		goto ay
	}
	bO = bN
az:
	bP = bO
	goto M
aw:
	bN = -2147483648
	goto ax
ay:
	bO = 0
	goto az
N:
	bQ = f << 3
	bR = bQ + 8
	if uint32(bR) < 8193 {
		goto aA
	}
	dx = m.G0
	g = dx - 32
	m.G0 = g
	F = bR
x:
	dy = *(*int32)(unsafe.Add(a, _consts[53]))
	if dy != 0 {
		goto aB
	}
	Fn10023(m)
	a = m.M
	goto x
c:
	bT = 2147483647
	if uint32(H) < uint32(bT) {
		goto aC
	}
	aM = bT
aD:
	bU = c + aM
	bV = f << 2
	bW = bV + 8
	if bW == 0 {
		goto aE
	}
	base.MemoryCopy(m, bU, aE, bW)
aE:
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = f << 1
	aN = aM
	bX = bV
	goto O
aA:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bQ+15)>>3))+uint32(_consts[54]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[14]))))
	aI = bS * 12
	i = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15])))
	dL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16])))
	if uint32(dL) <= uint32(i) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[15]))) = i + ae
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[17]))
	dO = 254
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(i)>>4)))) = uint8(dO)
	if ae == dM {
		H = i
		goto c
	}
	base.MemoryFill(m, c+i, int32(0), ae)
	H = i
	goto c
aG:
	H = aH
	goto c
aH:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = dI
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	fs = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(fs) >> 20)
	dJ = *(*int32)(unsafe.Add(a, _consts[57]))
	dK = Fn9991(m, dJ, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = g + 32
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[15]))) = h + ad
	dD = *(*int32)(unsafe.Add(a, _consts[17]))
	dE = -2
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(h)>>4)))) = uint8(dE)
	if ad == 0 {
		aH = h
		goto g
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dG+h, dF, ad)
	aH = h
	goto g
aB:
	dz = 0
	fp = *(*int64)(unsafe.Add(a, _consts[58]))
	fq = *(*int64)(unsafe.Add(a, _consts[59]))
	c9 = fp + fq
	fr = Fn10050(m)
	a = m.M
	if c9 < fr {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, c9)
	a = m.M
aJ:
	if !(uint32(F) < 8193) {
		dA = Fn10052(m, F, 0)
		a = m.M
		aH = dA
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[54]))))
	dB = Fn10048(m, aF)
	a = m.M
	if dB == 0 {
		goto aH
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[14]))))
	aG = aF * 12
	h = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[15])))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	if uint32(dC) <= uint32(h) {
		F = ad
		goto x
	}
	goto aI
aF:
	dP = m.G0
	j = dP - 32
	m.G0 = j
	G = ae
y:
	dQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if dQ != 0 {
		goto aK
	}
	Fn10023(m)
	a = m.M
	goto y
aL:
	H = aL
	goto c
aM:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = d0
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	fw = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(fw) >> 20)
	d1 = *(*int32)(unsafe.Add(a, _consts[57]))
	d2 = Fn9991(m, d1, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = j + 32
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[15]))) = k + af
	dV = *(*int32)(unsafe.Add(a, _consts[17]))
	dW = -2
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(k)>>4)))) = uint8(dW)
	if af == 0 {
		aL = k
		goto h
	}
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dY+k, dX, af)
	aL = k
	goto h
aK:
	dR = 0
	ft = *(*int64)(unsafe.Add(a, _consts[58]))
	fu = *(*int64)(unsafe.Add(a, _consts[59]))
	da = ft + fu
	fv = Fn10050(m)
	a = m.M
	if da < fv {
		goto aO
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, da)
	a = m.M
aO:
	if !(uint32(G) < 8193) {
		dS = Fn10052(m, G, 0)
		a = m.M
		aL = dS
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[54]))))
	dT = Fn10048(m, aJ)
	a = m.M
	if dT == 0 {
		goto aM
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[14]))))
	aK = aJ * 12
	k = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[15])))
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[16])))
	if uint32(dU) <= uint32(k) {
		G = af
		goto y
	}
	goto aN
aC:
	aM = H
	goto aD
P:
	ax = float64(588)
	X = base.I64_reinterpret_f64(ax)
	bp = X << 1
	if bp == 0 {
		goto z
	}
	if base.F64_ne(ax, ax) != 0 {
		goto z
	}
	C = base.I64_reinterpret_f64(b)
	bY = 2047
	ag = base.I32_wrap_i64(int64(uint64(C)>>52)) & bY
	if ag != bY {
		goto aP
	}
z:
	cR = base.F64_mul(b, ax)
	V = base.F64_div(cR, cR)
d:
	cT = V
	goto Q
aP:
	db = C << 1
	if uint64(bp) < uint64(db) {
		goto aQ
	}
	if db == bp {
		goto aR
	}
	cS = b
aS:
	V = cS
	goto d
aQ:
	aO = base.I32_wrap_i64(int64(uint64(X)>>52)) & 2047
	if ag != 0 {
		goto aT
	}
	bZ = 0
	dc = C << 12
	if dc < 0 {
		ah = bZ
		goto aU
	}
	dd = dc
	b0 = bZ
aV:
	b1 = b0 + -1
	de = dd << 1
	if -1 < de {
		dd = de
		b0 = b1
		goto aV
	}
	ah = b1
aU:
	df = C << (uint(base.I64_extend_i32_u(1-ah)) % 64)
	if aO != 0 {
		dh = df
		b2 = ah
		goto A
	}
	di = df
	b3 = ah
aW:
	dj = X << 12
	if 0 <= dj {
		goto aX
	}
	aP = 0
aY:
	bq = X << (uint(base.I64_extend_i32_u(1-aP)) % 64)
	br = di
	ai = b3
	aj = aP
aZ:
	if ai <= aj {
		bu = br
		aQ = ai
		goto B
	}
	bs = br
	b6 = ai
a0:
	bt = bs - bq
	if bt <= -1 {
		dm = bs
		goto C
	}
	if bt != 0 {
		dm = bt
		goto C
	}
	V = base.F64_mul(b, float64(0))
	goto d
aR:
	cS = base.F64_mul(b, float64(0))
	goto aS
A:
	bq = X&4503599627370495 | 4503599627370496
	br = dh
	ai = b2
	aj = aO
	goto aZ
aT:
	dg = C&4503599627370495 | 4503599627370496
	if aO == 0 {
		di = dg
		b3 = ag
		goto aW
	}
	dh = dg
	b2 = ag
	goto A
aX:
	dk = dj
	b4 = 0
a1:
	b5 = b4 + -1
	dl = dk << 1
	if -1 < dl {
		dk = dl
		b4 = b5
		goto a1
	}
	aP = b5
	goto aY
B:
	bv = bu - bq
	if bv <= -1 {
		az = bu
		goto D
	}
	if bv != 0 {
		az = bv
		goto D
	}
	V = base.F64_mul(b, float64(0))
	goto d
a2:
	bu = dn
	aQ = aj
	goto B
C:
	dn = dm << 1
	b7 = b6 + -1
	if aj < b7 {
		bs = dn
		b6 = b7
		goto a0
	}
	goto a2
D:
	if 4503599627370495 < uint64(az) {
		bx = az
		ak = aQ
		goto a3
	}
	bw = az
	b8 = aQ
a4:
	b9 = b8 + -1
	do = bw << 1
	if uint64(bw) < 2251799813685248 {
		bw = do
		b8 = b9
		goto a4
	}
	bx = do
	ak = b9
a3:
	if ak <= 0 {
		goto a5
	}
	dp = bx + -4503599627370496 | base.I64_extend_i32_u(ak)<<52
a6:
	V = base.F64_reinterpret_i64(dp | C&int64(-9223372036854775807-1))
	goto d
a5:
	dp = int64(uint64(bx) >> (uint(base.I64_extend_i32_u(1-ak)) % 64))
	goto a6
q:
	if base.F64_lt(A, float64(0)) != 0 {
		goto a7
	}
	ca = 2147483647
a8:
	if base.F64_ne(A, A) != 0 {
		goto a9
	}
	cb = ca
ba:
	cc = cb
	goto R
a7:
	ca = -2147483648
	goto a8
a9:
	cb = 0
	goto ba
S:
	cd = l << 3
	ce = cd + 8
	if uint32(ce) < 8193 {
		goto bb
	}
	d5 = m.G0
	n = d5 - 32
	m.G0 = n
	J = ce
E:
	d6 = *(*int32)(unsafe.Add(a, _consts[53]))
	if d6 != 0 {
		goto bc
	}
	Fn10023(m)
	a = m.M
	goto E
e:
	cg = 2147483647
	if uint32(L) < uint32(cg) {
		goto bd
	}
	aY = cg
be:
	ch = c + aY
	ci = l << 2
	cj = ci + 8
	if cj == 0 {
		goto bf
	}
	base.MemoryCopy(m, ch, I, cj)
bf:
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = l << 1
	ao = aY
	ck = ci
	goto T
bb:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cd+15)>>3))+uint32(_consts[54]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[14]))))
	aU = cf * 12
	p = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[15])))
	ej = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[16])))
	if uint32(ej) <= uint32(p) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[15]))) = p + am
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[17]))
	em = 254
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(p)>>4)))) = uint8(em)
	if am == ek {
		L = p
		goto e
	}
	base.MemoryFill(m, c+p, int32(0), am)
	L = p
	goto e
bh:
	L = aT
	goto e
bi:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eg
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	fA = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(fA) >> 20)
	eh = *(*int32)(unsafe.Add(a, _consts[57]))
	ei = Fn9991(m, eh, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = n + 32
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[15]))) = o + al
	eb = *(*int32)(unsafe.Add(a, _consts[17]))
	ec = -2
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(o)>>4)))) = uint8(ec)
	if al == 0 {
		aT = o
		goto i
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ee+o, ed, al)
	aT = o
	goto i
bc:
	d7 = 0
	fx = *(*int64)(unsafe.Add(a, _consts[58]))
	fy = *(*int64)(unsafe.Add(a, _consts[59]))
	dq = fx + fy
	fz = Fn10050(m)
	a = m.M
	if dq < fz {
		goto bk
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, dq)
	a = m.M
bk:
	if !(uint32(J) < 8193) {
		d8 = Fn10052(m, J, 0)
		a = m.M
		aT = d8
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[54]))))
	d9 = Fn10048(m, aR)
	a = m.M
	if d9 == 0 {
		goto bi
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[14]))))
	aS = aR * 12
	o = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[15])))
	ea = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	if uint32(ea) <= uint32(o) {
		J = al
		goto E
	}
	goto bj
bg:
	en = m.G0
	q = en - 32
	m.G0 = q
	K = am
F:
	eo = *(*int32)(unsafe.Add(a, _consts[53]))
	if eo != 0 {
		goto bl
	}
	Fn10023(m)
	a = m.M
	goto F
bm:
	L = aX
	goto e
bn:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ey
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	fE = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(fE) >> 20)
	ez = *(*int32)(unsafe.Add(a, _consts[57]))
	eA = Fn9991(m, ez, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = q + 32
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15]))) = r + an
	et = *(*int32)(unsafe.Add(a, _consts[17]))
	eu = -2
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(r)>>4)))) = uint8(eu)
	if an == 0 {
		aX = r
		goto j
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ew+r, ev, an)
	aX = r
	goto j
bl:
	ep = 0
	fB = *(*int64)(unsafe.Add(a, _consts[58]))
	fC = *(*int64)(unsafe.Add(a, _consts[59]))
	dr = fB + fC
	fD = Fn10050(m)
	a = m.M
	if dr < fD {
		goto bp
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, dr)
	a = m.M
bp:
	if !(uint32(K) < 8193) {
		eq = Fn10052(m, K, 0)
		a = m.M
		aX = eq
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[54]))))
	er = Fn10048(m, aV)
	a = m.M
	if er == 0 {
		goto bn
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[14]))))
	aW = aV * 12
	r = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	es = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[16])))
	if uint32(es) <= uint32(r) {
		K = an
		goto F
	}
	goto bo
bd:
	aY = L
	goto be
U:
	cl = s << 3
	cm = cl + 8
	if uint32(cm) < 8193 {
		goto bq
	}
	eC = m.G0
	t = eC - 32
	m.G0 = t
	O = cm
G:
	eD = *(*int32)(unsafe.Add(a, _consts[53]))
	if eD != 0 {
		goto br
	}
	Fn10023(m)
	a = m.M
	goto G
f:
	co = 2147483647
	if uint32(Q) < uint32(co) {
		goto bs
	}
	a6 = co
bt:
	cp = c + a6
	cq = s << 2
	cr = cq + 8
	if cr == 0 {
		goto bu
	}
	base.MemoryCopy(m, cp, N, cr)
bu:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = s << 1
	a7 = a6
	cs = cq
	goto V
bq:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cl+15)>>3))+uint32(_consts[54]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[14]))))
	a2 = cn * 12
	v = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	eQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[16])))
	if uint32(eQ) <= uint32(v) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[15]))) = v + aq
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[17]))
	eT = 254
	*(*uint8)(unsafe.Add(a, uint32(eS+int32(uint32(v)>>4)))) = uint8(eT)
	if aq == eR {
		Q = v
		goto f
	}
	base.MemoryFill(m, c+v, int32(0), aq)
	Q = v
	goto f
bw:
	Q = a1
	goto f
bx:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = eN
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	fI = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(fI) >> 20)
	eO = *(*int32)(unsafe.Add(a, _consts[57]))
	eP = Fn9991(m, eO, 33555012, t)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = t + 32
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15]))) = u + ap
	eI = *(*int32)(unsafe.Add(a, _consts[17]))
	eJ = -2
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(u)>>4)))) = uint8(eJ)
	if ap == 0 {
		a1 = u
		goto k
	}
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eL+u, eK, ap)
	a1 = u
	goto k
br:
	eE = 0
	fF = *(*int64)(unsafe.Add(a, _consts[58]))
	fG = *(*int64)(unsafe.Add(a, _consts[59]))
	ds = fF + fG
	fH = Fn10050(m)
	a = m.M
	if ds < fH {
		goto bz
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, ds)
	a = m.M
bz:
	if !(uint32(O) < 8193) {
		eF = Fn10052(m, O, 0)
		a = m.M
		a1 = eF
		goto k
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[54]))))
	eG = Fn10048(m, aZ)
	a = m.M
	if eG == 0 {
		goto bx
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[14]))))
	a0 = aZ * 12
	u = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	eH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	if uint32(eH) <= uint32(u) {
		O = ap
		goto G
	}
	goto by
bv:
	eU = m.G0
	w = eU - 32
	m.G0 = w
	P = aq
H:
	eV = *(*int32)(unsafe.Add(a, _consts[53]))
	if eV != 0 {
		goto bA
	}
	Fn10023(m)
	a = m.M
	goto H
bB:
	Q = a5
	goto f
bC:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	fM = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fM) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[57]))
	e7 = Fn9991(m, e6, 33555012, w)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto bB
bD:
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[15]))) = x + ar
	e0 = *(*int32)(unsafe.Add(a, _consts[17]))
	e1 = -2
	*(*uint8)(unsafe.Add(a, uint32(e0+int32(uint32(x)>>4)))) = uint8(e1)
	if ar == 0 {
		a5 = x
		goto l
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, e3+x, e2, ar)
	a5 = x
	goto l
bA:
	eW = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[58]))
	fK = *(*int64)(unsafe.Add(a, _consts[59]))
	dt = fJ + fK
	fL = Fn10050(m)
	a = m.M
	if dt < fL {
		goto bE
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, dt)
	a = m.M
bE:
	if !(uint32(P) < 8193) {
		eX = Fn10052(m, P, 0)
		a = m.M
		a5 = eX
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[54]))))
	eY = Fn10048(m, a3)
	a = m.M
	if eY == 0 {
		goto bC
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[14]))))
	a4 = a3 * 12
	x = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[15])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[16])))
	if uint32(eZ) <= uint32(x) {
		P = ar
		goto H
	}
	goto bD
bs:
	a6 = Q
	goto bt
W:
	fb = 0
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	fn = *(*float64)(unsafe.Add(a, _consts[60]))
	cv = base.I32_trunc_sat_f64_u(fn)
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto bF
	}
	cx = cw
bG:
	cy = cu + cx
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(cy+l1>>8))))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(cy+fc<<9+l1<<1&510+768))))
	fe = *(*int32)(unsafe.Add(a, _consts[52]))
	cz = cu
	cA = fd<<2 + fe
	goto X
bF:
	cx = cv
	goto bG
r:
	bb = a8 & 255
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = R + l0
	d = *(*int32)(unsafe.Add(a, uint32(bc)))
	fg = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if d != fg {
		at = l0
		goto bH
	}
	cG = d << 3
	cH = cG + 8
	if uint32(cH) < 8193 {
		goto bI
	}
	fh = Fn10019(m, cH, 0)
	a = m.M
	S = fh
m:
	cJ = 2147483647
	if uint32(S) < uint32(cJ) {
		goto bJ
	}
	be = cJ
bK:
	cK = R + be
	cL = d<<2 + 8
	if cL == 0 {
		goto bL
	}
	base.MemoryCopy(m, cK, bc, cL)
bL:
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = d << 1
	at = be
bH:
	cM = R + at
	*(*int32)(unsafe.Add(a, uint32(cM))) = d + 1
	if bb == 0 {
		av = d
		goto n
	}
	if d < 1 {
		av = d
		goto n
	}
	bf = at + d<<2 + R + 8
	au = d
bM:
	cN = bf + -4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO&255 <= bb {
		av = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cO
	if 1 < au {
		bf = cN
		au = au + -1
		goto bM
	}
	av = 0
n:
	*(*int32)(unsafe.Add(a, uint32(cM+av<<2)+8)) = l1<<8 | bb
	T = at
	goto a
bI:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cG+15)>>3))+uint32(_consts[54]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[14]))))
	bd = cI * 12
	y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	fi = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16])))
	if uint32(fi) <= uint32(y) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15]))) = y + as
	fj = 0
	fk = *(*int32)(unsafe.Add(a, _consts[17]))
	fl = 254
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(y)>>4)))) = uint8(fl)
	if as == fj {
		S = y
		goto m
	}
	base.MemoryFill(m, R+y, int32(0), as)
	S = y
	goto m
bN:
	fm = Fn10019(m, as, 0)
	a = m.M
	S = fm
	goto m
bJ:
	be = S
	goto bK
}
func Fn9152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, q, r, j, e, k, S, T, s, t, U, V, l, W, X, Y int64
	var Z, aa, u, v, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, w, x, y, au, av, aw, ax, ay, az int64
	var aA, aB, aC, f, aD, aE, aF, aG, aH, aI, z, A, aJ, aK, B int64
	var aL, b, n, i, C, o, D, E, F, G, H, aM, aN, aO, aP, aQ int32
	var g, aR, aS, aT, aU, I, h, J, K, aV, c, L, N, O, P, aW int32
	var aX, aY int32
	var aZ, Q, a0, a1, a2, p, R, a3, a4 float64
	d = 0
	aL = m.G0
	b = aL - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = 4294967295
	j = q & r
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	n = base.I32_trunc_sat_f64_u(aZ)
	i = base.I32_wrap_i64(q)
	C = i & -129
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(Q)
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k = e & r
	if k != d {
		goto d
	}
	if o != 0 {
		goto d
	}
	D = 1
	E = base.B2i32(j == 2)
	F = 0
	G = base.B2i32(n == F)
	if base.B2i32(i == D)|(base.B2i32(C == 67)|(E&G|(E&base.B2i32(n == D)|base.B2i32(j == 7)&G))) == F {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
b:
	m.G0 = b + 304
	return
i:
	Fn10017(m, 42, 46856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 46720)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 46672)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 4 {
		goto k
	}
	H = 0
	if base.B2i32(C != 67)&(base.B2i32(5 < i)&(base.B2i32(j != 7)|base.B2i32(n != H))) == H {
		goto f
	}
k:
	s = 4676645165396393984
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	Fn9303(m, b+288, b+208, b+192, -811401934)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if base.I32_wrap_i64(l) != 6 {
		goto f
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W&4294967167 != 67 {
		goto l
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
m:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = a0
	u = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	Fn9870(m, b+256, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = af
f:
	if k != 0 {
		goto n
	}
	if o == 0 {
		goto o
	}
	if e == 0 {
		goto e
	}
n:
	if e != 7 {
		goto p
	}
	if o == 0 {
		goto e
	}
p:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag&4294967167 != 67 {
		goto q
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
r:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	if k != 6 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	Fn9876(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l3))) = x
o:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g = base.I32_wrap_i64(y)
	switch g + -33 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	if g == 4 {
		goto i
	}
w:
	if 6 < g {
		goto c
	}
	if g == 1 {
		goto c
	}
	if g&-129 == 67 {
		goto c
	}
	A = y & 4294967295
	N = base.B2i32(A == 2)
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = base.I32_trunc_sat_f64_u(a4)
	P = base.B2i32(O == 0)
	if N&P != 0 {
		goto c
	}
	if N&base.B2i32(O == 1) != 0 {
		goto c
	}
	if base.B2i32(A == 7)&P == 0 {
		goto x
	}
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	goto b
a:
	return
l:
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	Fn9072(m, b+288, b+176)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto m
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn9072(m, b+288, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
s:
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	h = b + 288
	J = 32
	K = b + J
	aV = m.G0
	c = aV - 48
	m.G0 = c
	aF = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	Fn8721(m, c+J, c+16)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if L == 33 {
		goto y
	}
	if L != 6 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 4607182418800017408
g:
	m.G0 = c + 48
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_eq(a3, float64(0)) != 0 {
		goto w
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = *(*int64)(unsafe.Add(a, uint32(aU+base.I32_trunc_sat_f64_u(a1))))
	if 18444492273895866367 < uint64(f) {
		goto A
	}
	p = base.F64_reinterpret_i64(f)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.I32_trunc_sat_f64_u(p) != 0 {
		goto B
	}
	R = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	goto b
v:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ay&4294967167 != 67 {
		goto D
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto b
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR == 1 {
		au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
		av = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = av
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	Fn9062(m, l0, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
D:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	Fn9072(m, l0, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
A:
	if f&4398046511104 != 0 {
		I = b + 288
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		a2 = *(*float64)(unsafe.Add(a, uint32(b)+288))
		p = a2
		goto h
	}
	p = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
B:
	R = float64(1)
	goto C
z:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto g
y:
	aH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	Fn8786(m, h, c)
	a = m.M
	goto g
x:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto b
}
func Fn9158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, bz, l, f, c, b, A, bA, aa, aD, n, B, aE, P, bB, o int32
	var C, bC, bD, bE, ab, bF, Q, ac, p, bG, bH, bI, bJ, bK, ad, bL int32
	var bM, bN, bO, aF, R, ae, q, bP, bQ, bR, bS, bT, r, D, bU, bV int32
	var bW, af, bX, S, ag, s, bY, bZ, b0, b1, b2, ah, b3, b4, b5, b6 int32
	var E, aG, d, aH, aI, aJ, aK, aL, F, G, aM, aN, b7, aO, b8, aP int32
	var aQ, b9, aR, aS, ca, cb, cc, aT, g, ai, aj, cd, ak, aU, al, h int32
	var t, ce, cf, am, cg, aV, aW, an, aX, H, aY, aZ, a0, a1, a2, ch int32
	var a3, a4, I, a5, a6, ao, ap, ci, u, J, cj, ck, cl, aq, cm, T int32
	var ar, v, cn, co, cp, cq, cr, as, cs, ct, cu, cv, a7, U, at, w int32
	var cw, cx, cy, cz, cA, x, K, cB, cC, cD, au, cE, V, av, y, cF int32
	var cG, cH, cI, cJ, aw, cK, cL, cM, cN, L, a8, e, a9, cO, ba, cP int32
	var cQ, cR, cS, bb, bc, cT, bd, W, cU, ax, ay, X, be, bf, cV, Y int32
	var az, Z, cW, bg, N, bh, bi, cX, bj, bk, cY, bl, aA, cZ, c0, c1 int32
	var bm, bn, c2, bo, bp, c3, c4, c5, bq, br, c6, c7, aB, c8, c9, da int32
	var aC, db, dc, bs, dd, de, df, i, z int32
	var dg, dh, j, k, di, O float64
	var dj, dk, bt, dl, dm, dn, do, bu, dp, dq, dr, ds, dt, du, dv, dw int64
	var bv, dx, dy, dz, dA, bw, dB, dC, dD, dE, bx, dF, dG int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bD, bL, bO, bV, b3, b6, ck, cs, cv, cC, cK, cN
	by = 0
	bz = m.G0
	l = bz - 32
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.I32_trunc_sat_f64_u(dg)
	b = f + c
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if bA == by {
		goto v
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l1 <= aa {
		z = A
		goto b
	}
	if aa != 0 {
		goto w
	}
	aD = 1
x:
	n = aD
y:
	if n < l1 {
		n = n << 1
		goto y
	}
	if 8 < uint32(n) {
		goto z
	}
	B = n
A:
	aE = 9
	if uint32(B) < uint32(aE) {
		goto B
	}
	P = B * aE
C:
	if uint32(P) < 8193 {
		goto D
	}
	bB = m.G0
	o = bB - 32
	m.G0 = o
	C = P
j:
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	if bC != 0 {
		goto E
	}
	Fn10023(m)
	a = m.M
	goto j
b:
	m.G0 = l + 32
	return z
a:
	z = i
	goto b
k:
	c6 = 7
	c7 = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = int32(uint32(c) >> 13)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+aB))))
	switch c8 + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
c:
	i = br
	goto a
v:
	g = f + A
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	if l1 <= int32(1)<<(uint(ai)%32) {
		z = A
		goto b
	}
	aj = ai & 31
	cd = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	if -1 < cd {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak < 1 {
		H = 0
		goto I
	}
	aU = 0
	al = aU
	h = g
	t = aU
J:
	ce = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ce != 0 {
		goto K
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	if cf&255 == 5 {
		an = t
		goto L
	}
K:
	if al == t {
		goto M
	}
	dt = *(*int64)(unsafe.Add(a, uint32(h)))
	du = *(*int64)(unsafe.Add(a, uint32(h)+8))
	am = g + t*20
	cg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(am))) = dt
M:
	aV = t + 1
	if aV < t {
		goto N
	}
	aW = aV
O:
	an = aW
L:
	aX = al + 1
	if ak != aX {
		al = aX
		h = h + 20
		t = an
		goto J
	}
	H = an
I:
	aY = (ak - H) * 20
	if aY == 0 {
		goto P
	}
	base.MemoryFill(m, g+H*20, int32(0), aY)
P:
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a0 = aZ & 127
	if aZ&8 != 0 {
		goto Q
	}
	j = base.F64_convert_i32_u(a0)
R:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto l
	}
	a3 = base.I32_trunc_sat_f64_s(j)
	a4 = H
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(a3)
	if a4<<2 <= int32(3)<<(uint(aj)%32) {
		z = A
		goto b
	}
H:
	I = int32(2) << (uint(aj) % 32)
	if I < 16 {
		ao = 0
		goto m
	}
	if 32768 < uint32(I) {
		goto T
	}
	k = base.F64_convert_i32_u(I * 5)
U:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto n
	}
	ao = base.I32_trunc_sat_f64_s(k)
m:
	ap = int32(int64(ao) + int64(int32(40)<<(uint(aj)%32)))
	if uint32(ap) < 8193 {
		goto V
	}
	ci = m.G0
	u = ci - 32
	m.G0 = u
	J = ap
o:
	cj = *(*int32)(unsafe.Add(a, _consts[53]))
	if cj != 0 {
		goto W
	}
	Fn10023(m)
	a = m.M
	goto o
w:
	aD = aa
	goto x
d:
	aG = 2147483647
	if uint32(E) < uint32(aG) {
		goto X
	}
	d = aG
Y:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aH == 0 {
		goto Z
	}
	aI = f + A
	aJ = 8
	aK = f + d
	aL = 0
	F = aL
	G = aL
aa:
	aM = G & -8
	dh = *(*float64)(unsafe.Add(a, uint32(aI+aJ+aM+F)))
	*(*float64)(unsafe.Add(a, uint32(aK+aJ+aM+F))) = dh
	aN = F & -64
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aN+G))))
	*(*uint8)(unsafe.Add(a, uint32(aK+aN+G))) = uint8(b7)
	aO = F + 8
	if aH<<3 != aO {
		F = aO
		G = G + 1
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(B)
	if c == 0 {
		i = d
		goto a
	}
	b8 = 0
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	if aP == b8 {
		i = d
		goto a
	}
	aQ = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aP) {
		goto ab
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[62]))
	aR = int32(uint32(c) >> 5)
	aS = b9 + aR&134217472 + aR&224
	dr = *(*int64)(unsafe.Add(a, uint32(aS)))
	ds = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if dr&(int64(1)<<(uint(base.I64_extend_i32_u(aQ))%64))&(ds^-1) == 0 {
		goto ac
	}
ab:
	ca = *(*int32)(unsafe.Add(a, _consts[63]))
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(c)>>9)))) = uint8(cb)
ac:
	cc = *(*int32)(unsafe.Add(a, _consts[17]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cc+aQ))))
	if aT == 7 {
		i = d
		goto a
	}
	if aT != 246 {
		br = d
		goto k
	}
	z = d
	goto b
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[54]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[14]))))
	ae = aF * 12
	q = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[16])))
	if uint32(bP) <= uint32(q) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15]))) = q + R
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[17]))
	bS = 254
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(q)>>4)))) = uint8(bS)
	if R == bQ {
		E = q
		goto d
	}
	base.MemoryFill(m, f+q, int32(0), R)
	E = q
	goto d
z:
	B = (n + 7) & 2147483640
	goto A
B:
	P = B<<3 + 8
	goto C
ae:
	E = ad
	goto d
af:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	dm = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(dm) >> 20)
	bN = *(*int32)(unsafe.Add(a, _consts[57]))
	bO = Fn9991(m, bN, 33555012, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = o + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15]))) = p + Q
	bH = *(*int32)(unsafe.Add(a, _consts[17]))
	bI = -2
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(p)>>4)))) = uint8(bI)
	if Q == 0 {
		ad = p
		goto f
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bK+p, bJ, Q)
	ad = p
	goto f
E:
	bD = 0
	dj = *(*int64)(unsafe.Add(a, _consts[58]))
	dk = *(*int64)(unsafe.Add(a, _consts[59]))
	bt = dj + dk
	dl = Fn10050(m)
	a = m.M
	if bt < dl {
		goto ah
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, bt)
	a = m.M
ah:
	if !(uint32(C) < 8193) {
		bE = Fn10052(m, C, 0)
		a = m.M
		ad = bE
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[54]))))
	bF = Fn10048(m, ab)
	a = m.M
	if bF == 0 {
		goto af
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[14]))))
	ac = ab * 12
	p = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	if uint32(bG) <= uint32(p) {
		C = Q
		goto j
	}
	goto ag
ad:
	bT = m.G0
	r = bT - 32
	m.G0 = r
	D = R
p:
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
	if bU != 0 {
		goto ai
	}
	Fn10023(m)
	a = m.M
	goto p
aj:
	E = ah
	goto d
ak:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = b4
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	dq = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(dq) >> 20)
	b5 = *(*int32)(unsafe.Add(a, _consts[57]))
	b6 = Fn9991(m, b5, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = r + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15]))) = s + S
	bZ = *(*int32)(unsafe.Add(a, _consts[17]))
	b0 = -2
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(s)>>4)))) = uint8(b0)
	if S == 0 {
		ah = s
		goto g
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b2+s, b1, S)
	ah = s
	goto g
ai:
	bV = 0
	dn = *(*int64)(unsafe.Add(a, _consts[58]))
	do = *(*int64)(unsafe.Add(a, _consts[59]))
	bu = dn + do
	dp = Fn10050(m)
	a = m.M
	if bu < dp {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, bu)
	a = m.M
am:
	if !(uint32(D) < 8193) {
		bW = Fn10052(m, D, 0)
		a = m.M
		ah = bW
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[54]))))
	bX = Fn10048(m, af)
	a = m.M
	if bX == 0 {
		goto ak
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[14]))))
	ag = af * 12
	s = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	if uint32(bY) <= uint32(s) {
		D = S
		goto p
	}
	goto al
X:
	d = E
	goto Y
N:
	aW = 2147483647
	goto O
l:
	if base.F64_lt(j, float64(0)) != 0 {
		goto an
	}
	a1 = 2147483647
ao:
	if base.F64_ne(j, j) != 0 {
		goto ap
	}
	a2 = a1
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = a2
	a4 = ch
	goto S
Q:
	j = base.F64_convert_i32_u(a0 | 32)
	goto R
an:
	a1 = -2147483648
	goto ao
ap:
	a2 = 0
	goto aq
n:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ar
	}
	a5 = 2147483647
as:
	if base.F64_ne(k, k) != 0 {
		goto at
	}
	a6 = a5
au:
	ao = a6
	goto m
T:
	k = base.F64_convert_i32_s(I * 10)
	goto U
ar:
	a5 = -2147483648
	goto as
at:
	a6 = 0
	goto au
e:
	a8 = 2147483647
	if uint32(L) < uint32(a8) {
		goto av
	}
	e = a8
aw:
	a9 = f + e
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = cO * 20
	if ba == 0 {
		goto ax
	}
	base.MemoryCopy(m, a9, g, ba)
ax:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	cQ = cP + 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+19)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if I < 16 {
		goto ay
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	cS = cR | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cS)
	dD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dE
	bb = 16
	bc = l + bb
	cT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*float64)(unsafe.Add(a, uint32(l)))
	W = bd + base.I32_trunc_sat_f64_u(di)
	cU = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ax = bd + cU
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+19)))
	X = ay & 31
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	bf = int32(1) << (uint(ay) % 32)
	if bf < bb {
		Y = cT
		goto q
	}
	if 15 < uint32(X) {
		goto az
	}
	O = base.F64_convert_i32_u(int32(5) << (uint(X) % 32))
aA:
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_s(O)
q:
	az = int32(int64(ax) + int64(int32(20)<<(uint(ay)%32)))
	if Y == 0 {
		goto aB
	}
	base.MemoryFill(m, az, int32(0), Y)
aB:
	if be < 1 {
		goto aC
	}
	Z = 0
aD:
	cW = *(*int32)(unsafe.Add(a, uint32(ax+Z*20)))
	bg = cW
aE:
	N = bg & int32(int64(int32(2)<<(uint(X)%32))+int64(int32(-1)))
	if bf < 32769 {
		goto aF
	}
	bh = 2
	bi = az + int32(uint32(N)>>(uint(bh)%32))*20 + N<<(uint(bh)%32)&12
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cX != 0 {
		goto s
	}
	bj = Z + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	aA = bj
aG:
	if aA != be {
		Z = aA
		goto aD
	}
aC:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = bx
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = bx
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	c0 = cZ & 223
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(c0)
ay:
	if c == 0 {
		i = e
		goto a
	}
	c1 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[53]))
	if bm == c1 {
		i = e
		goto a
	}
	bn = int32(uint32(c) >> 4)
	if uint32(c) < uint32(bm) {
		goto aH
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[62]))
	bo = int32(uint32(c) >> 5)
	bp = c2 + bo&134217472 + bo&224
	dF = *(*int64)(unsafe.Add(a, uint32(bp)))
	dG = *(*int64)(unsafe.Add(a, uint32(bp)+16))
	if dF&(int64(1)<<(uint(base.I64_extend_i32_u(bn))%64))&(dG^-1) == 0 {
		goto aI
	}
aH:
	c3 = *(*int32)(unsafe.Add(a, _consts[63]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(c)>>9)))) = uint8(c4)
aI:
	c5 = *(*int32)(unsafe.Add(a, _consts[17]))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c5+bn))))
	if bq == 7 {
		i = e
		goto a
	}
	if bq == 246 {
		z = e
		goto b
	}
	br = e
	goto k
V:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[54]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[14]))))
	at = a7 * 12
	w = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15])))
	cw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	if uint32(cw) <= uint32(w) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15]))) = w + U
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[17]))
	cz = 254
	*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(w)>>4)))) = uint8(cz)
	if U == cx {
		L = w
		goto e
	}
	base.MemoryFill(m, f+w, int32(0), U)
	L = w
	goto e
aK:
	L = as
	goto e
aL:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = ct
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	dy = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(dy) >> 20)
	cu = *(*int32)(unsafe.Add(a, _consts[57]))
	cv = Fn9991(m, cu, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = u + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[15]))) = v + T
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	cp = -2
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(v)>>4)))) = uint8(cp)
	if T == 0 {
		as = v
		goto h
	}
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cr+v, cq, T)
	as = v
	goto h
W:
	ck = 0
	dv = *(*int64)(unsafe.Add(a, _consts[58]))
	dw = *(*int64)(unsafe.Add(a, _consts[59]))
	bv = dv + dw
	dx = Fn10050(m)
	a = m.M
	if bv < dx {
		goto aN
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, bv)
	a = m.M
aN:
	if !(uint32(J) < 8193) {
		cl = Fn10052(m, J, 0)
		a = m.M
		as = cl
		goto h
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[54]))))
	cm = Fn10048(m, aq)
	a = m.M
	if cm == 0 {
		goto aL
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[14]))))
	ar = aq * 12
	v = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[15])))
	cn = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	if uint32(cn) <= uint32(v) {
		J = T
		goto o
	}
	goto aM
aJ:
	cA = m.G0
	x = cA - 32
	m.G0 = x
	K = U
t:
	cB = *(*int32)(unsafe.Add(a, _consts[53]))
	if cB != 0 {
		goto aO
	}
	Fn10023(m)
	a = m.M
	goto t
aP:
	L = aw
	goto e
aQ:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = cL
	*(*int32)(unsafe.Add(a, uint32(x))) = K
	dC = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(dC) >> 20)
	cM = *(*int32)(unsafe.Add(a, _consts[57]))
	cN = Fn9991(m, cM, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = x + 32
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[15]))) = y + V
	cG = *(*int32)(unsafe.Add(a, _consts[17]))
	cH = -2
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(y)>>4)))) = uint8(cH)
	if V == 0 {
		aw = y
		goto i
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cJ+y, cI, V)
	aw = y
	goto i
aO:
	cC = 0
	dz = *(*int64)(unsafe.Add(a, _consts[58]))
	dA = *(*int64)(unsafe.Add(a, _consts[59]))
	bw = dz + dA
	dB = Fn10050(m)
	a = m.M
	if bw < dB {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	Fn10051(m, bw)
	a = m.M
aS:
	if !(uint32(K) < 8193) {
		cD = Fn10052(m, K, 0)
		a = m.M
		aw = cD
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[54]))))
	cE = Fn10048(m, au)
	a = m.M
	if cE == 0 {
		goto aQ
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[14]))))
	av = au * 12
	y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[15])))
	cF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[16])))
	if uint32(cF) <= uint32(y) {
		K = V
		goto t
	}
	goto aR
av:
	e = L
	goto aw
r:
	cV = Fn10005(m, O)
	a = m.M
	Y = cV
	goto q
az:
	O = base.F64_convert_i32_s(int32(10) << (uint(X) % 32))
	goto aA
aT:
	bl = Z + 1
	*(*uint16)(unsafe.Add(a, uint32(bk))) = uint16(bl)
	aA = bl
	goto aG
s:
	bg = N + 1
	goto aE
aF:
	bk = az + N>>3*20 + N<<1&14
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if cY == 0 {
		goto aT
	}
	goto s
u:
	df = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(c)>>4)))) = uint8(c6)
	goto c
G:
	if c&8191 != 0 {
		goto c
	}
	goto u
F:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[64]))
	aC = da + aB*12
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	if db&8 == c9 {
		bs = aB
		goto aU
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bs = dc
aU:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	de = base.I32_rem_u_s(c-bs<<13, dd)
	if de == 0 {
		goto u
	}
	goto c
	goto c
}
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var C, a, D, E, F, g, G, H, e, I, J, K, f, L, N, O int32
	var P, Q int32
	var c, h, i, R, S, T, U, j, V, W, k, X, Y, l, n, Z int64
	var aa, ab, ac, o, p, ad, ae, q, af, ag, r, s, ah, ai, aj, ak int64
	var t, u, al, am, an, ao, ap, aq, ar, as, at, au, v, d, w, x int64
	var av, aw, ax, ay int64
	var az, y, z, aA, A, B, aB, aC float64
	C = m.G0
	a = C - 2672
	m.G0 = a
	if 33030144 <= uint32(a+608) {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(D-(a+608)) < 131073 {
		goto f
	}
	Fn8678(m, a+608)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	h = 4658498825491578880
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	R = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	Fn9646(m, l0, a+352, a+336, a+320, a+304, a+288)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = base.I32_trunc_sat_f64_u(az)
	j = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+8)))
	if j != 0 {
		goto j
	}
	if g == 0 {
		goto g
	}
j:
	V = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = W
	Fn9683(m, a+2656, a+272)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if 1 < uint64(k+-1) {
		goto k
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto b
	}
g:
	m.G0 = a + 2672
	return
a:
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto c
	}
	aA = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aA) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = n
	Z = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	Fn9293(m, a+592, a+240, a+224)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	p = 4697652778154065920
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = o
	ad = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ae
	Fn9233(m, a+576, a+208, a+192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if 1 < uint64(q+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(b, uint32(l3)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto h
	}
i:
	f = base.I32_wrap_i64(j)
	if f < 6 {
		goto d
	}
	if base.B2i32(f == 7)&base.B2i32(g == 0) != 0 {
		goto d
	}
	if f|128 == 195 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = r
	s = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = s
	ah = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	Fn9293(m, a+544, a+160, a+144)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
n:
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = t
	u = 4697653671507263488
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	al = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = am
	Fn9233(m, a+560, a+128, a+112)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if an != 1 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if ao != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = 1
	aB = *(*float64)(unsafe.Add(b, uint32(a)+576))
	aC = *(*float64)(unsafe.Add(b, uint32(a)+560))
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_add(aB, aC)
o:
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = v
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	x = 4680773281802878976
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	av = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	Fn9122(m, a+416, a+64, a+48, a+32, a+16)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = ay
	Fn10015(m, a)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if k == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = Y
	H = Fn10003(m, a+256)
	b = m.M
	if H != 0 {
		goto g
	}
	goto b
c:
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ac
	goto l
e:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = as
	Fn9558(m, a+2656, a+96, a+80)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = au
	goto o
h:
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = 0
	goto e
m:
	if q == 0 {
		goto i
	}
	af = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ag
	K = Fn10003(m, a+176)
	b = m.M
	if K == 0 {
		goto i
	}
	goto h
d:
	aj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ak
	goto n
}
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, d, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G int32
	var c, e, H, I, J, K, f, L, N, O, P, g, Q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah, ai int64
	var aj, k, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, i, aC, aD, aE, aF, aG, aH, j, aI, aJ, aK, aL int64
	var aM, l, n float64
	o = m.G0
	b = o - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+704)) < 131073 {
		goto e
	}
	Fn8678(m, b+704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 71 < d {
		goto g
	}
	switch d + -13 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if d == 67 {
		goto j
	}
k:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	Fn10157(m, b+640, b+48, 1236488, 6357776)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 2752
	return
a:
	return
j:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	Fn9617(m, l0, b+192, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto b
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	Fn9180(m, b+656, b+400, b+384, b+368)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
l:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aj
	Fn8778(m, b+528, b+496)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(k+-1) {
		goto m
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+528))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto d
	}
	goto c
n:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(aM))+12))
	if w == u {
		goto o
	}
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	Fn10157(m, b+672, b+304, 1236488, 6352520)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	Fn9870(m, b+688, b+288, b+272, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
p:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto b
i:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Fn8952(m, l0, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn9069(m, l0, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	if d == 72 {
		goto n
	}
	if d == 81 {
		goto l
	}
	if d != 195 {
		goto k
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	Fn9528(m, l0, b+352, b+336, b+320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
o:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	Fn8738(m, b+688, b+240, b+224, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto p
d:
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	Fn10157(m, b+624, b+464, 1236488, 6357704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	Fn9870(m, b+656, b+448, b+432, b+416)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
m:
	if k == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	A = Fn10003(m, b+480)
	a = m.M
	if A == 0 {
		goto c
	}
	goto d
	goto d
}
