package p263

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p262"
	"unsafe"
)

func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var C, a, D, E, F, i, d, G, H, I, n, j, f, k, o, J int32
	var K, p, L, N, O, P, Q, R, S, T, U, V, W int32
	var c, q, X, Y, Z, aa, ab, e, ac, ad, r, s, ae, t, af, ag int64
	var ah, u, ai, aj, ak, al, am, v, an, ao, ap, aq, ar, as, at, au int64
	var w, av, h, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, x, y int64
	var l, aH, aI, aJ, aK, aL, aM, aN, aO, z, g, A, B, aP, aQ, aR int64
	var aS int64
	var aT, aU, aV, aW, aX, aY float64
	C = m.G0
	a = C - 2832
	m.G0 = a
	if 33030144 <= uint32(a+784) {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(D-(a+784)) < 131073 {
		goto d
	}
	Fn8678(m, a+784)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	F = 0
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	d = i + l1
	q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	aT = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = q
	X = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = X
	Fn10157(m, a+736, a+352, 489872, 4376328)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	Fn9551(m, a+768, a+336)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ab
	Fn9551(m, a+592, a+320)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+592))
	n = base.I32_trunc_sat_f64_u(aU)
	j = i + n
	f = F
	k = i
f:
	o = *(*int32)(unsafe.Add(b, uint32(j)))
	if o <= f {
		goto g
	}
	if uint32(o) <= uint32(f) {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if uint32(J) <= uint32(f) {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+4))
	e = *(*int64)(unsafe.Add(b, uint32(k+K)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e
c:
	s = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = s
	ae = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ae
	if base.I32_wrap_i64(s) != 0 {
		goto i
	}
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_u(n)
	t = 72
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = t
	af = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	Fn9424(m, a+592, a+304, f)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ah
i:
	aV = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = aV
	u = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = u
	ai = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ai
	Fn10157(m, a+704, a+288, 489872, 4376400)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = am
	Fn8774(m, a+592, a+272, a+256)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+592))
	if base.F64_ne(aW, float64(0)) != 0 {
		f = f + 1
		k = k + 8
		goto f
	}
	aX = *(*float64)(unsafe.Add(b, uint32(d)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = aX
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = v
	an = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = an
	Fn10157(m, a+672, a+240, 487344, 4376472)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if ao&4294967167 != 67 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aq
k:
	at = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = au
	aY = *(*float64)(unsafe.Add(b, uint32(d)+104))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = aY
	w = int64(*(*uint8)(unsafe.Add(b, uint32(d)+112)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = w
	av = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = av
	Fn10157(m, a+624, a+208, 487128, 4376544)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	aw = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aB
	Fn9876(m, a+608, a+192, a+176, a+160, a+144)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+616))
	if aC&4294967167 != 67 {
		goto l
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aE
e:
	x = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = y
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = 4687006138342834176
	aH = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = 4692371205330567168
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = 4692117493022457856
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	Fn10143(m, a+576, 5, a+432)
	b = m.M
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aO
	Fn9870(m, a+560, a+112, a+96, a+80)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g
	A = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	B = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	aP = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aQ
	Fn9118(m, a+416, a+64, a+48, a+32, a+16)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = aS
	Fn10015(m, a)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = r
	goto c
g:
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ad
	m.G0 = a + 2832
	return
h:
	if e&4398046511104 != 0 {
		p = a + 592
		*(*int64)(unsafe.Add(b, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
j:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = as
	Fn9072(m, a+592, a+224)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto k
l:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aG
	Fn9072(m, a+512, a+128)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, j, h, k, d, e, l, T, U, V, W, i, n int32
	var o, X, Y, c, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap int32
	var p, q, aq, ar, as, r, s, at, au, av, aw, t, ax, f, ay, az int64
	var aA, aB, u, g, aC, v, w, aD, x, y, aE, aF, aG, aH, z, A int64
	var B, aI, aJ, aK, C, D, E, aL, aM, aN, F, G, H, aO, aP, aQ int64
	var I, J, K, aR, aS, aT, L, N, O, aU, aV, aW, aX, aY, aZ, a0 int64
	var P int64
	var a1, a2, a3 float64
	Q = m.G0
	b = Q - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+784)) < 131073 {
		goto b
	}
	Fn8678(m, b+784)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
	j = 1
	h = Fn10114(m, l1, j)
	a = m.M
	k = 2
	Fn9120(m, b+752, k)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	e = d + base.I32_trunc_sat_f64_u(a1)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(j)
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if l != 0 {
		goto c
	}
	T = Fn10115(m, 487248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(T)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	aq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	Fn9394(m, b+768, b+464, 2298120, b+448)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	s = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	av = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	Fn9304(m, b+768, b+432, b+416, b+400)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	if base.I32_wrap_i64(t) == 0 {
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	Fn9166(m, b+688, b+384, 487272, b+368, 4347456, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	i = d + h
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+3024)))
	a2 = *(*float64)(unsafe.Add(a, uint32(o)+3016))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	Fn9881(m, b+688, b+352, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	v = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = a3
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto f
	}
	Fn10056(m, h)
	a = m.M
f:
	Y = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = Fn10113(m, c+4196, Y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(Z)
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	Fn10157(m, b+768, b+320, 376, 4347600)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	y = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	Fn9136(m, b+688, b+304, b+288, b+272, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn10113(m, c+4197, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(ac)
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	A = 4692115568877109248
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aI = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	Fn9430(m, b+688, b+256, b+240, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn10113(m, c+4198, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ae)
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = C
	D = 4692117630461411328
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = D
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	Fn9430(m, b+688, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, c+4199, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(ag)
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	G = 4692119004850946048
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	Fn9430(m, b+688, b+160, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, c+4200, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ai)
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	J = 4692118180217225216
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	aR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	Fn9430(m, b+688, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn10113(m, c+4201, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ak)
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	N = 4692116118632923136
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	aU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn9430(m, b+688, b+64, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto g
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn9166(m, b+688, b+16, 487272, b, 4348104, 1)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
		m.G0 = b + 2832
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, k, c, e, g, T, l, U, V, W, X, d, Y int32
	var n, Z, o, p, aa, f, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap int32
	var q, r, aq, ar, as, s, t, at, au, av, aw, u, ax, h, ay, az int64
	var aA, aB, v, i, aC, w, x, j, aD, y, z, aE, A, B, aF, aG int64
	var aH, aI, C, D, E, aJ, aK, aL, F, G, H, aM, aN, aO, I, J int64
	var K, aP, aQ, aR, L, N, O, aS, aT, aU, aV, aW, aX, aY, P int64
	var aZ, a0, a1, a2, a3 float64
	Q = m.G0
	b = Q - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+752)) < 131073 {
		goto b
	}
	Fn8678(m, b+752)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	k = 2
	c = Fn10114(m, l1, k)
	a = m.M
	Fn9120(m, b+720, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = e + base.I32_trunc_sat_f64_u(aZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(T)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if l != 0 {
		goto c
	}
	U = Fn10115(m, 440736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(U)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	aq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	Fn9394(m, b+736, b+448, 2260176, b+432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	t = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = t
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aw
	Fn9304(m, b+736, b+416, b+400, b+384)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ax
	if base.I32_wrap_i64(u) == 0 {
		goto e
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	Fn9166(m, b+656, b+368, 6328, b+352, 3770736, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	d = e + c
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + Y
	v = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1984)))
	a0 = *(*float64)(unsafe.Add(a, uint32(n)+1976))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	Fn9881(m, b+656, b+336, b+320)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	w = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a1
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(o)
	p = e + o
	x = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1968)))
	a2 = *(*float64)(unsafe.Add(a, uint32(p)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = x
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	aD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	Fn9881(m, b+656, b+304, b+288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a3
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto g
	}
	Fn10056(m, c)
	a = m.M
g:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn10113(m, f+2917, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ab)
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	aE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn10157(m, b+736, b+272, 376, 3772824)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	B = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	Fn9136(m, b+656, b+256, b+240, b+224, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn10113(m, f+2918, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ae)
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	D = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn9430(m, b+656, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, f+2919, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ag)
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	G = 4691319385019645952
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	Fn9430(m, b+656, b+160, b+144, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn10113(m, f+2920, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ai)
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	J = 4691319659897552896
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	Fn9430(m, b+656, b+112, b+96, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn10113(m, f+2921, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(ak)
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = 4691320072214413312
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn9430(m, b+656, b+64, b+48, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am == 0 {
		goto h
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9166(m, b+656, b+16, 6328, b, 3774552, 1)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
		m.G0 = b + 2800
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, ah, c, v, ai, f, aj, g, q, ak, w, x, y int32
	var al, am, an, z, A, B, h, ao, i, r, ap, C, D, E, aq, ar int32
	var as, F, G, H, j, at, k, s, au, I, J, K, av, aw, ax, L int32
	var N, O, l, ay, n, t, az, P, Q, R, aA, aB, aC, S, T, U int32
	var d, V, aD, aE, aF, aG, W, o, aH, p, u, aI, X, Y, Z, aJ int32
	var aK, aL int32
	var e, aa, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var ab, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, ac, ad int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz float64
	ae = m.G0
	b = ae - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+400)) < 131073 {
		goto b
	}
	Fn8678(m, b+400)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	ah = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = c + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
	bn = *(*float64)(unsafe.Add(a, uint32(v)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	aM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn10157(m, b+368, b+240, 6328, 4164360)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l3)))
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aN == 7 {
		goto h
	}
	f = 0
i:
	if f == 0 {
		g = ah
		goto j
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aj
j:
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[5])))
	if int32(uint32(q)>>16) != g {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + ak
	x = q & 65535
	y = x << 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	z = w + y + q&65528 + 8
	A = al
k:
	B = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aQ == 7 {
		goto l
	}
	h = B
m:
	if h == 0 {
		i = B
		goto n
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
n:
	bq = *(*float64)(unsafe.Add(a, uint32(z)))
	if i == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[6])))
	if int32(uint32(r)>>16) != i {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	C = c + ap
	D = r & 65535
	E = D << 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	F = C + E + r&65528 + 8
	G = aq
o:
	H = 0
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aT == 7 {
		goto p
	}
	j = H
q:
	if j == 0 {
		k = H
		goto r
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
r:
	bs = *(*float64)(unsafe.Add(a, uint32(F)))
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[7])))
	if int32(uint32(s)>>16) != k {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + au
	J = s & 65535
	K = J << 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	L = I + K + s&65528 + 8
	N = av
s:
	O = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aW == 7 {
		goto t
	}
	l = O
u:
	if l == 0 {
		n = O
		goto v
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ay
v:
	bu = *(*float64)(unsafe.Add(a, uint32(L)))
	if n == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[8])))
	if int32(uint32(t)>>16) != n {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + az
	Q = t & 65535
	R = Q << 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	S = aA
	T = P + R + t&65528 + 8
w:
	bv = *(*float64)(unsafe.Add(a, uint32(T)))
	bw = *(*float64)(unsafe.Add(a, uint32(l4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = 5
	Fn9120(m, b+352, U)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(b)+352))
	d = c + base.I32_trunc_sat_f64_u(bx)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bs
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bq
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bu
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bv
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bw
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if V != 0 {
		goto x
	}
	aD = Fn10115(m, 462944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(aD)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	Fn9394(m, b+272, b+160, 2277816, b+144)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
y:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a6
	Fn9900(m, b+336, b+128, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	Fn10157(m, b+320, b+96, 289144, 4164720)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = 0
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 7 {
		goto z
	}
	o = W
A:
	if o == 0 {
		p = W
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aH
B:
	if p == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[10])))
	if int32(uint32(u)>>16) != p {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	X = c + aI
	Y = u & 65535
	Z = Y << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bz = *(*float64)(unsafe.Add(a, uint32(X+Z+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bz
C:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ad
	bd = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn9870(m, b+288, b+64, b+48, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto D
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn10004(m, l0, b+16, b)
	a = m.M
E:
	m.G0 = b + 2448
	return
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(bo)
	goto i
c:
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	Fn9162(m, b+272, b+224, 428544, 4164432)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	z = b + 272
	A = an
	goto k
l:
	h = base.I32_trunc_sat_f64_u(bp)
	goto m
d:
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	Fn9162(m, b+272, b+208, 317016, 4164504)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	F = b + 272
	G = as
	goto o
p:
	j = base.I32_trunc_sat_f64_u(br)
	goto q
e:
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn9162(m, b+272, b+192, 430904, 4164576)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	L = b + 272
	N = ax
	goto s
t:
	l = base.I32_trunc_sat_f64_u(bt)
	goto u
f:
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aY
	Fn9162(m, b+272, b+176, 430920, 4164648)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	S = aC
	T = b + 272
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(V)
	goto y
z:
	o = base.I32_trunc_sat_f64_u(by)
	goto A
g:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	Fn9162(m, b+272, b+80, 263232, 4164792)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto C
D:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	goto E
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, e, f, d, g, X, Y, Z int32
	var c, aa, ab, ac, ad, ae, af, h, i, ag, ah, j, ai, aj, ak, al int64
	var k, l, n, o, am, an, ao, ap, aq, ar, as, at, p, q, au, av int64
	var aw, ax, ay, az, r, aA, aB, aC, aD, s, t, aE, aF, aG, aH, aI int64
	var aJ, u, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, v, aW int64
	var aX, aY, aZ, a0 int64
	var w, x, y, z, A, B, a1, a2, a3 float64
	C = m.G0
	b = C - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+608)) < 131073 {
		goto f
	}
	Fn8678(m, b+608)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	c = 0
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
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	Fn10157(m, b+592, b+432, 621496, 5103240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	G = Fn10129(m, b+416, 637464, 9)
	a = m.M
	if G == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 2656
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn10157(m, b+480, b+400, 316048, 5105400)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	Fn5697(m, b+576, l1, b+384, b+368)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(j+-1) {
		goto i
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+576))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto c
	}
j:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	Fn10157(m, b+480, b+336, 316048, 5105472)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	Fn10157(m, b+560, b+320, 674248, 5105544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn9870(m, b+544, b+304, b+288, b+272)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ar
	Fn10157(m, b+528, b+256, 3152, 5105616)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10157(m, b+480, b+240, 316048, 5106480)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	Fn5699(m, b+512, l1, b+224, b+208, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(r+-1) {
		goto k
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+512))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) != 1 {
		goto d
	}
l:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn10157(m, b+480, b+144, 316048, 5110800)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aE
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn5700(m, b+496, l1, b+128, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(u+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+496))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto e
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if V == 0 {
		goto h
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	Fn9166(m, b+480, b+48, 111736, b+32, 5110872, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	e = 2
	Fn9120(m, b+480, e)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	d = f + base.I32_trunc_sat_f64_u(a2)
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a3
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	if g != 0 {
		goto o
	}
	X = Fn10115(m, 675664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(X)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	Fn9394(m, b+480, b+16, 2431680, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	if j == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	J = Fn10003(m, b+352)
	a = m.M
	if J != 0 {
		goto j
	}
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
k:
	if r == 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aB
	R = Fn10003(m, b+160)
	a = m.M
	if R != 0 {
		goto l
	}
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
m:
	if u == 0 {
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	U = Fn10003(m, b+64)
	a = m.M
	if U != 0 {
		goto n
	}
	goto e
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto p
}
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, r, c, d, ab, e, n, ac, s, t int32
	var u, ad, ae, af, v, f, ag, g, o, ah, w, x, y, ai, aj, z int32
	var h, ak, i, p, al, A, B, C, am, an, D, j, k, ao, l, q int32
	var ap, E, F, G, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, H, I int64
	var J, K, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var L, N, O, P, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, Q, R int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, S, T, be, bf, bg, bh int64
	var bi, bj, U int64
	var bk, bl, bm, bn, bo, bp, bq, br float64
	V = m.G0
	b = V - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	Fn9878(m, b+512, b+384, b+368)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	Fn10157(m, b+496, b+352, 97528, 3102936)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aa = Fn10129(m, b+336, 107128, 13)
	a = m.M
	if aa == 0 {
		goto h
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto i
	}
	d = r
j:
	if d == 0 {
		e = r
		goto k
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ab
k:
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[12])))
	if int32(uint32(n)>>16) != e {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	s = c + ac
	t = n & 65535
	u = t << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	bl = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bl
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = I
	J = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	Fn9876(m, b+448, b+304, b+288, b+272, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn10157(m, b+480, b+240, 141216, 3103080)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	v = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aQ == 7 {
		goto m
	}
	f = v
n:
	if f == 0 {
		g = v
		goto o
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ag
o:
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[13])))
	if int32(uint32(o)>>16) != g {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	w = c + ah
	x = o & 65535
	y = x << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aR
	bn = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bn
p:
	L = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn9876(m, b+416, b+208, b+192, b+176, b+160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	z = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto q
	}
	h = z
r:
	if h == 0 {
		i = z
		goto s
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ak
s:
	if i == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[14])))
	if int32(uint32(p)>>16) != i {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + al
	B = p & 65535
	C = B << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a1
	bp = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bp
t:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	Fn9876(m, b+416, b+128, b+112, b+96, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
u:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2576
	return
a:
	return
h:
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba == 7 {
		goto v
	}
	k = D
w:
	if k == 0 {
		l = D
		goto x
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(j+k)+6)))
	l = ao
x:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+l<<2&28)+uint32(_consts[15])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+k)+12))
	E = j + ap
	F = q & 65535
	G = F << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	br = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = br
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bj
	Fn9876(m, b+480, b+48, b+32, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto u
i:
	d = base.I32_trunc_sat_f64_u(bk)
	goto j
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aF
	Fn9162(m, b+448, b+320, 244464, 3103008)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
m:
	f = base.I32_trunc_sat_f64_u(bm)
	goto n
d:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	Fn9162(m, b+416, b+224, 269432, 3103152)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
q:
	h = base.I32_trunc_sat_f64_u(bo)
	goto r
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	Fn9162(m, b+416, b+144, 245352, 3103224)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto t
v:
	k = base.I32_trunc_sat_f64_u(bq)
	goto w
f:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	Fn9162(m, b+480, b+64, 245352, 3103296)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ad, b, ae, af, v, c, e, ag, f, q, ah, w, x, y, ai, aj int32
	var z, g, ak, h, r, al, A, B, C, am, an, D, i, ao, j, s int32
	var ap, E, F, G, aq, ar, as, at, H, d, au, k, t, av, I, J int32
	var K, L, aw, N, l, ax, n, u, ay, O, P, Q, az, aA, aB, aC int32
	var o, aD, aE, aF, aG, aH, aI, R, S, T, U, aJ, aK, aL, aM, aN int64
	var aO, V, W, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, p, X, Y int64
	var aZ, a0, a1, a2, a3, a4, a5, Z, a6, a7, a8, a9, ba, bb, bc, bd int64
	var aa, ab, be, bf, bg, bh, bi, bj, ac int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt float64
	ad = m.G0
	b = ad - 2496
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aF == 7 {
		goto i
	}
	e = v
j:
	if e == 0 {
		f = v
		goto k
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ag
k:
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[16])))
	if int32(uint32(q)>>16) != f {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	w = c + ah
	x = q & 65535
	y = x << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aG
	bl = *(*float64)(unsafe.Add(a, uint32(w+y+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bl
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = S
	T = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = R
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	Fn9870(m, b+2480, b+288, b+272, b+256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aL == 7 {
		goto m
	}
	g = z
n:
	if g == 0 {
		h = z
		goto o
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ak
o:
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(r)>>16) != h {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + al
	B = r & 65535
	C = B << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aM
	bn = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bn
p:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	Fn9881(m, b+384, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aR == 7 {
		goto q
	}
	i = D
r:
	if i == 0 {
		j = D
		goto s
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
s:
	if j == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(s)>>16) != j {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + ap
	F = s & 65535
	G = F << 3
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aS
	bp = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bp
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn10157(m, b+368, b+176, 133880, 3812208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn9933(m, b+2480, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto u
	}
	H = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto v
	}
	d = H
w:
	if d == 0 {
		k = H
		goto x
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = au
x:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	av = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	I = c + av
	J = t & 65535
	K = 3
	L = J << (uint(K) % 32)
	br = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(I+L+t&65528)+8)) = br
	*(*uint8)(unsafe.Add(a, uint32(I+J+L&524224))) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < uint32(K) {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	N = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto y
	}
	l = N
z:
	if l == 0 {
		n = N
		goto A
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ax
A:
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[20])))
	if int32(uint32(u)>>16) != n {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + ay
	P = u & 65535
	Q = P << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bb
	bt = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = bt
B:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn9870(m, b+2480, b+32, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == 0 {
		goto C
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
D:
	m.G0 = b + 2496
	return
a:
	return
i:
	e = base.I32_trunc_sat_f64_u(bk)
	goto j
c:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	Fn9162(m, b+2480, b+304, 444056, 3811992)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
m:
	g = base.I32_trunc_sat_f64_u(bm)
	goto n
d:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	Fn9162(m, b+2480, b+240, 444096, 3812064)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto p
q:
	i = base.I32_trunc_sat_f64_u(bo)
	goto r
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	Fn9162(m, b+2480, b+192, 443768, 3812136)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto t
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	d = base.I32_trunc_sat_f64_u(bq)
	goto w
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	Fn9166(m, b+2480, b+80, 444168, b+64, 3812280, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
y:
	l = base.I32_trunc_sat_f64_u(bs)
	goto z
h:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	Fn9162(m, b+2480, b+48, 444200, 3812352)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto B
C:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto D
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, W, h, j, k, X, Y, Z, i, c, aa, ab, ac int32
	var l, ad, ae, af, ag, ah, n, ai, aj, ak, al, am, an, o, ao, ap int32
	var aq, ar, as int32
	var p, q, r, s, t, at, au, av, u, d, v, w, aw, x, ax, y int64
	var z, ay, az, A, e, B, C, aA, D, aB, aC, aD, aE, aF, E, F int64
	var G, f, H, I, aG, J, aH, aI, aJ, K, L, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, N, g, O, P, Q, R, aS, aT int64
	var S, aU, aV float64
	T = m.G0
	b = T - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+528)) < 131073 {
		goto f
	}
	Fn8678(m, b+528)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	W = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Fn10114(m, W, 1)
	a = m.M
	k = h + j
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(q)
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = S
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto g
	}
	Fn10056(m, j)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = Fn10113(m, X+404, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(Y)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	s = 4683570989139755008
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = t
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn9183(m, b+464, b+288, b+272, b+256, 1723580762)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = base.I32_trunc_sat_f64_u(S)
	c = h + i
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aa) < 2 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 0 {
		goto h
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
b:
	w = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	if base.I32_wrap_i64(w) != 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(i)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	Fn9424(m, b+496, b+240, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	y = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	Fn8774(m, b+464, b+224, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(aU, float64(0)) != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto k
	}
j:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aA
	if base.I32_wrap_i64(C) != 0 {
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(i)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	aB = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aB
	Fn9424(m, b+464, b+192, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aD
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn10157(m, b+464, b+176, 97528, 2700672)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	ak = Fn10129(m, b+160, 128576, 5)
	a = m.M
	if ak == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(al) < 2 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(am) {
		goto n
	}
m:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
d:
	I = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	aG = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aG
	if base.I32_wrap_i64(I) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(i)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aH
	Fn9424(m, b+464, b+144, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
o:
	K = 4683573188163010560
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	Fn8774(m, b+464, b+128, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_eq(aV, float64(0)) != 0 {
		goto p
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aq == 0 {
		goto q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn10004(m, l0, b+16, b)
	a = m.M
r:
	m.G0 = b + 2576
	return
a:
	return
p:
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = O
	P = 4683573737918824448
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	R = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	Fn9118(m, b+368, b+96, b+80, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn10015(m, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+ac)))
	if d == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = v
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		l = b + 464
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(h+ah)))
	if e == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = B
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		n = b + 464
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+an)+8))
	if f == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = H
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		o = b + 464
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto r
}
func Fn2807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, Q, r, d, f, R, g, n, S, s, t, u, T, U int32
	var V, W, v, h, X, i, o, Y, w, x, y, Z, aa, ab, ac, ad int32
	var j, e, p, ae, af, k, ag, l, q, ah, z, A, B, ai, aj, ak int32
	var al, am int32
	var c, an, ao, ap, aq, C, D, ar, as, at, au, av, aw, E, ax, ay int64
	var az, aA, aB, aC, aD, aE, F, G, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, H, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3, I, J, a4, a5, a6, a7, a8, a9, K int64
	var ba, bb, L, N, bc, bd, be, bf, bg, bh float64
	O = m.G0
	b = O - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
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
	r = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = R
l:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(n)>>16) != g {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	s = d + S
	t = n & 65535
	u = t << 3
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	bb = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bb
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn9881(m, b+352, b+304, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	Fn9878(m, b+464, b+272, b+256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(E+-1) {
		goto n
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+464))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto e
	}
b:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 2544
	return
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(ba)
	goto k
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	Fn9162(m, b+352, b+320, 441728, 3783264)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto m
o:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	v = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB == 7 {
		goto p
	}
	h = v
q:
	if h == 0 {
		i = v
		goto r
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = X
r:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(o)>>16) != i {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	w = d + Y
	x = o & 65535
	y = x << 3
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	bd = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bd
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	aF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn10157(m, b+416, b+208, 222232, 3783408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aI
	Fn10157(m, b+400, b+192, 222240, 3783480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if aJ != 1 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	be = *(*float64)(unsafe.Add(a, uint32(b)+400))
	bf = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_add(be, bf)
t:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	j = Fn10049(m, ad, 72)
	a = m.M
	e = d + j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	aP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn10109(m, j, p, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(j)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn8761(m, b+368, b+128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	Fn9876(m, b+352, b+112, b+96, b+80, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto u
	}
	k = 0
v:
	if k == 0 {
		l = p
		goto w
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ag
w:
	if l == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[24])))
	if int32(uint32(q)>>16) != l {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	z = d + ah
	A = q & 65535
	B = A << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	bh = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bh
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	Fn10157(m, b+432, b+32, 222304, 3783624)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ak == 0 {
		goto o
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	Fn9166(m, b+352, b+16, 222304, b, 3783696, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
n:
	if E == 0 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ay
	W = Fn10003(m, b+240)
	a = m.M
	if W == 0 {
		goto b
	}
	goto e
p:
	h = base.I32_trunc_sat_f64_u(bc)
	goto q
f:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	Fn9162(m, b+352, b+224, 442144, 3783336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
g:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn9558(m, b+384, b+176, b+160)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
u:
	k = base.I32_trunc_sat_f64_u(bg)
	goto v
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	Fn9162(m, b+352, b+48, 441624, 3783552)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, al, b, B, s, f, C, am, an, t, c, h, ao, i, u, ap int32
	var D, E, F, aq, ar, G, j, as, k, v, at, H, I, J, au, l int32
	var av, aw, ax, K, L, ay, az, N, w, x, g, O, aA, aB, P, aC int32
	var Q, aD, R, S, d, e, T, aE, aF, aG, aH, U, V, n, aI, o int32
	var y, aJ, W, X, Y, aK, aL, aM, aN, aO, aP, aQ, Z, aa, z, ab int32
	var ac, aR, A, aS, aT, aU, aV int32
	var p, aW, aX, aY, aZ, ad, ae, a0, a1, a2, a3, a4, a5, af, a6, ag int64
	var ah, a7, a8, a9, ba, q, bb, bc, bd, be, ai, aj, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ak int64
	var bw, bx, by, bz, bA, bB float64
	_, _, _ = az, aA, aG
	r = 0
	al = m.G0
	b = al - 2464
	m.G0 = b
	B = -1
	s = r
	f = r
	C = r
j:
	if B == 1 {
		d = s
		e = f
		T = C
		goto b
	}
	if 33030144 <= uint32(b+400) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+400)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	Fn8678(m, b+400)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto k
	}
	h = t
l:
	if h == 0 {
		i = t
		goto m
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ao
m:
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[25])))
	if int32(uint32(u)>>16) != i {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	D = c + ap
	E = u & 65535
	F = E << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	bx = *(*float64)(unsafe.Add(a, uint32(D+F+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = bx
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn10157(m, b+352, b+144, 263512, 3537744)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a1
	G = 0
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2 == 7 {
		goto o
	}
	j = G
p:
	if j == 0 {
		k = G
		goto q
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = as
q:
	if k == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(v)>>16) != k {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	H = c + at
	I = v & 65535
	J = I << 3
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	bz = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = bz
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	l = b + 376
	if base.I32_wrap_i64(af) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aV != 2 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
v:
	m.G0 = b + 2464
	return
a:
	aQ = int32(m.ExcTag)
	bt = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
b:
	if T != 0 {
		goto y
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn9881(m, b+248, b+80, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 2
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	U = aF
z:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = U + -1
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto A
	}
	n = V
B:
	if n == 0 {
		o = V
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aI
C:
	if o == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[28])))
	if int32(uint32(y)>>16) != o {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	W = d + aJ
	X = y & 65535
	Y = X << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bB = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = bB
D:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
k:
	h = base.I32_trunc_sat_f64_u(bw)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	Fn9162(m, b+312, b+160, 245536, 3537672)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	j = base.I32_trunc_sat_f64_u(by)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = f
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	Fn9162(m, b+296, b+128, 245536, 3537816)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
s:
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9166(m, b+280, b+112, 263512, b+96, 3537888, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[27])) = L
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[29]))
	if K < ay {
		Q = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = l
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	if N <= w {
		O = w
		goto F
	}
	x = w
G:
	if x != 0 {
		goto H
	}
	g = 8
I:
	if g < N {
		x = g
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = g
	O = g
F:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[30]))
	P = Fn8674(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = P
	if P != 0 {
		goto J
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = *(*int32)(unsafe.Add(a, _consts[30]))
	R = aD + Q*164 + -164
	S = b + 180
	if S == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = c
	e = l
	T = 0
	goto b
J:
	aC = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = aC
	goto h
H:
	g = x << 1
	goto I
K:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	ai = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 1
	U = aH
	goto z
A:
	n = base.I32_trunc_sat_f64_u(bA)
	goto B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	Fn9162(m, b+200, b+48, 245536, 3537960)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	Fn9166(m, b+184, b+32, 263512, b+16, 3538032, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	aO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aO != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = e
	br = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	Fn10015(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
w:
	Z = int32(bt)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 180
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ac == 0 {
		goto i
	}
	if ab == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if aR == ab {
		goto L
	}
	A = 0
M:
	if A != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(b)+2460))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2456))
		B = A
		s = aS
		f = aT
		C = aa
		goto j
	}
	Fn66(m, z, aa)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = ac
	goto M
u:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	goto v
}
func Fn3333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, aa, ab, ac, o, d, ad, e, c, ae, p, f, af, q, ag int32
	var ah, ai, aj, ak, al, r, s, am, t, u, an, v, w, ao, x, y int32
	var ap, z, A, aq, B, C, ar, D, E, as, at int32
	var F, au, av, G, aw, ax, ay, H, I, az, aA, aB, aC, aD, aE, aF int64
	var aG, J, g, aH, K, L, h, aI, N, O, i, aJ, P, Q, j, aK int64
	var R, S, k, aL, T, U, l, aM, V, W, n, aN, X, Y int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 float64
	_ = ac
	Z = m.G0
	b = Z - 2592
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+544)) < 131073 {
		goto b
	}
	Fn8678(m, b+544)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	ac = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	d = Fn10114(m, l1, 8)
	a = m.M
	ad = Fn10113(m, o+4746, d)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + e
	ae = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(ad)
	Fn10056(m, d)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
	p = 2
	Fn9120(m, b+512, p)
	a = m.M
	aO = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = e + base.I32_trunc_sat_f64_u(aO)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if q != 0 {
		goto c
	}
	ag = Fn10115(m, 537440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ag)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	aw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	Fn9394(m, b+464, b+320, 2327496, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	I = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	aB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9304(m, b+464, b+288, b+272, b+256)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn10113(m, o+4748, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak == 0 {
		goto e
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn9166(m, b+528, b+240, 455464, b+224, 4470144, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(r)
	s = e + r
	J = int64(*(*uint8)(unsafe.Add(a, uint32(s)+3760)))
	aP = *(*float64)(unsafe.Add(a, uint32(s)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	aH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	Fn9881(m, b+464, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	K = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = aQ
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(t)
	u = e + t
	L = int64(*(*uint8)(unsafe.Add(a, uint32(u)+3776)))
	aR = *(*float64)(unsafe.Add(a, uint32(u)+3768))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9881(m, b+464, b+176, b+160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	N = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aS
	if uint32(base.I32_wrap_i64(N)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(v)
	w = e + v
	O = int64(*(*uint8)(unsafe.Add(a, uint32(w)+3792)))
	aT = *(*float64)(unsafe.Add(a, uint32(w)+3784))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	Fn9881(m, b+464, b+144, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+464))
	P = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aU
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(x)
	y = e + x
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(y)+3808)))
	aV = *(*float64)(unsafe.Add(a, uint32(y)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	aK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	Fn9881(m, b+464, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+464))
	R = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aW
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(z)
	A = e + z
	S = int64(*(*uint8)(unsafe.Add(a, uint32(A)+3824)))
	aX = *(*float64)(unsafe.Add(a, uint32(A)+3816))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn9881(m, b+464, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+464))
	T = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aY
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(B)
	C = e + B
	U = int64(*(*uint8)(unsafe.Add(a, uint32(C)+2976)))
	aZ = *(*float64)(unsafe.Add(a, uint32(C)+2968))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = U
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	aM = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	Fn9881(m, b+464, b+48, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	V = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = a0
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(D)
	E = e + D
	W = int64(*(*uint8)(unsafe.Add(a, uint32(E)+2992)))
	a1 = *(*float64)(unsafe.Add(a, uint32(E)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn9881(m, b+464, b+16, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	X = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = a2
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2592
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, r, c, e, V, f, n, W, s, t, u, X, Y int32
	var Z, v, g, aa, h, o, ab, w, x, y, ac, ad, ae, af, z, i int32
	var ag, j, p, ah, A, B, C, ai, D, aj, ak, al, am, E, k, an int32
	var l, q, ao, F, G, H, ap, aq, ar int32
	var d, as, at, au, av, I, J, aw, ax, ay, az, aA, aB, aC, aD, K int64
	var L, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, N int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, O, P, Q, R, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn float64
	S = m.G0
	b = S - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	U = m.ExcPending
	if U != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if as == 7 {
		goto h
	}
	e = r
i:
	if e == 0 {
		f = r
		goto j
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = V
j:
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(n)>>16) != f {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	s = c + W
	t = n & 65535
	u = t << 3
	at = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	bg = *(*float64)(unsafe.Add(a, uint32(s+u+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bg
k:
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	Fn9881(m, b+480, b+320, b+304)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn9907(m, b+368, b+288)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto l
	}
	g = v
m:
	if g == 0 {
		h = v
		goto n
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aa
n:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + ab
	x = o & 65535
	y = x << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	bi = *(*float64)(unsafe.Add(a, uint32(w+y+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bi
o:
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	Fn9881(m, b+448, b+256, b+240)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	Fn10157(m, b+464, b+224, 97528, 3105456)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	af = Fn10129(m, b+208, 104024, 11)
	a = m.M
	if af == 0 {
		goto p
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	z = 0
	bj = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aM == 7 {
		goto q
	}
	i = z
r:
	if i == 0 {
		j = z
		goto s
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ag
s:
	if j == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(p)>>16) != j {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + ah
	B = p & 65535
	C = B << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	bk = *(*float64)(unsafe.Add(a, uint32(A+C+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bk
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	D = c + l1
	bl = *(*float64)(unsafe.Add(a, uint32(D)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bl
	N = int64(*(*uint8)(unsafe.Add(a, uint32(D)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	aS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn10157(m, b+384, b+176, 237912, 3105600)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn9876(m, b+368, b+160, b+144, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if al == 0 {
		goto u
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	Fn9166(m, b+368, b+96, 141216, b+80, 3105672, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	E = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto v
	}
	k = E
w:
	if k == 0 {
		l = E
		goto x
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = an
x:
	if l == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[37])))
	if int32(uint32(q)>>16) != l {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + ao
	G = q & 65535
	H = G << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a8
	bn = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bn
g:
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	R = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		m.G0 = b + 2544
		return
	}
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(bf)
	goto i
c:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn9162(m, b+368, b+336, 244960, 3105312)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	g = base.I32_trunc_sat_f64_u(bh)
	goto m
d:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	Fn9162(m, b+368, b+272, 269624, 3105384)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto o
q:
	i = base.I32_trunc_sat_f64_u(bj)
	goto r
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn9162(m, b+368, b+192, 245448, 3105528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
u:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k = base.I32_trunc_sat_f64_u(bm)
	goto w
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	Fn9162(m, b+368, b+64, 245008, 3105744)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, u, c, e, ah, f, p, ai, v, w, x, aj, ak int32
	var y, g, al, h, q, am, z, A, B, an, ao, C, i, ap, j, r int32
	var aq, D, E, F, ar, as, G, k, at, l, s, au, H, I, J, av int32
	var aw, ax, K, n, ay, o, t, az, L, N, O, aA, aB int32
	var d, aC, aD, aE, aF, P, Q, aG, aH, aI, aJ, aK, aL, R, S, T int64
	var U, aM, aN, aO, aP, V, W, aQ, aR, aS, aT, aU, aV, aW, aX, X int64
	var Y, aY, aZ, a0, a1, a2, a3, Z, a4, a5, a6, a7, a8, a9, ba, bb int64
	var aa, ab, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, ac, ad, bq, br float64
	ae = m.G0
	b = ae - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+416)) < 131073 {
		goto b
	}
	Fn8678(m, b+416)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC == 7 {
		goto k
	}
	e = u
l:
	if e == 0 {
		f = u
		goto m
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ah
m:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[38])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ai
	w = p & 65535
	x = w << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	bj = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bj
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Fn10157(m, b+368, b+272, 262944, 3297768)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	y = 0
	bk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aI == 7 {
		goto o
	}
	g = y
p:
	if g == 0 {
		h = y
		goto q
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
q:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[39])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + am
	A = q & 65535
	B = A << 3
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	bl = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bl
r:
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	Fn10157(m, b+320, b+240, 262992, 3297912)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = T
	C = 0
	bm = *(*float64)(unsafe.Add(a, uint32(l1)))
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aM == 7 {
		goto s
	}
	i = C
t:
	if i == 0 {
		j = C
		goto u
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
u:
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[40])))
	if int32(uint32(r)>>16) != j {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aq
	E = r & 65535
	F = E << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	bn = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bn
v:
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	Fn9870(m, b+336, b+208, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU == 7 {
		goto w
	}
	k = G
x:
	if k == 0 {
		l = G
		goto y
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
y:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[41])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + au
	I = s & 65535
	J = I << 3
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aV
	bp = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bp
z:
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn9876(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(Z+-1) {
		goto A
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto g
	}
h:
	K = 0
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto B
	}
	n = K
C:
	if n == 0 {
		o = K
		goto D
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ay
D:
	if o == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[42])))
	if int32(uint32(t)>>16) != o {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + az
	N = t & 65535
	O = N << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a9
	br = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = br
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
E:
	m.G0 = b + 2464
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bi)
	goto l
c:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	Fn9162(m, b+400, b+288, 245536, 3297696)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bk)
	goto p
d:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aL
	Fn9162(m, b+320, b+256, 245536, 3297840)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(bm)
	goto t
e:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	Fn9162(m, b+320, b+224, 277632, 3297984)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(bo)
	goto x
f:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn9162(m, b+320, b+160, 289696, 3298056)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto z
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	goto E
A:
	if Z == 0 {
		goto h
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	ax = Fn10003(m, b+80)
	a = m.M
	if ax == 0 {
		goto h
	}
	goto g
B:
	n = base.I32_trunc_sat_f64_u(bq)
	goto C
i:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	Fn9162(m, b+320, b+64, 281096, 3298128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var v, a, w, x, y, d, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P int32
	var c, Q, R, S, e, T, U, V, W, f, X, Y, g, Z, aa, ab int64
	var h, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, j, k, l, n, aO, aP, aQ, aR int64
	var o int64
	var aS, p, q, aT, r, s, t, u float64
	v = m.G0
	a = v - 2688
	m.G0 = a
	if 33030144 <= uint32(a+640) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(w-(a+640)) < 131073 {
		goto d
	}
	Fn8678(m, a+640)
	b = m.M
	x = m.ExcPending
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(b, _consts[1]))
	d = y + l1
	aS = *(*float64)(unsafe.Add(b, uint32(d)+40))
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = aS
	R = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = S
	Fn10157(m, a+608, a+432, 146776, 3888096)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	T = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = W
	Fn9870(m, a+496, a+416, a+400, a+384)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+504))
	if 1 < uint64(f+-1) {
		goto h
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+496))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	m.G0 = a + 2688
	return
a:
	return
e:
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	aT = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Z
	Fn10157(m, a+576, a+352, 444400, 3888168)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(a)+584))
	if D != 6 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ab
	Fn8778(m, a+464, a+256)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+472))
	if 1 < uint64(h+-1) {
		goto j
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+464))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto f
	}
g:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aD
	Fn9870(m, a+544, a+144, a+128, a+112)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aF
l:
	i = *(*int64)(unsafe.Add(b, uint32(a)+568))
	if 1 < uint64(i+-1) {
		goto m
	}
	t = *(*float64)(unsafe.Add(b, uint32(a)+560))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
	goto b
h:
	if f == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = Y
	B = Fn10003(m, a+368)
	b = m.M
	if B == 0 {
		goto b
	}
	goto e
i:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	Fn10157(m, a+512, a+336, 96720, 6221904)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ax
	Fn9876(m, a+560, a+320, a+304, a+288, a+272)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
f:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = af
	Fn10157(m, a+528, a+224, 96720, 3888240)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = an
	Fn9876(m, a+544, a+208, a+192, a+176, a+160)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
j:
	if h == 0 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ad
	E = Fn10003(m, a+240)
	b = m.M
	if E == 0 {
		goto g
	}
	goto f
c:
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aJ
	Fn10157(m, a+592, a+80, 444960, 3888312)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	Fn10157(m, a+448, a+64, 146776, 3888384)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j
	Fn10157(m, a+448, a+48, 136208, 3888456)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = n
	aO = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aQ
	Fn9870(m, a+448, a+32, a+16, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	if i == 0 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aH
	K = Fn10003(m, a+96)
	b = m.M
	if K == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, b, aa, ab, u, c, e, ac, f, l, ad, v, w, x, ae, y int32
	var g, af, h, n, ag, z, A, B, ah, ai, aj, ak, C, al, am, an int32
	var D, i, ao, j, o, ap, E, F, G, aq, ar, H, as, at, au, av int32
	var d, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, I, J, aG, K, aH int64
	var aI, L, aJ, aK, aL, aM, aN, aO, p, N, aP, aQ, aR, aS, q, r int64
	var O, k, P, aT, aU, Q, aV, R, S, T, U, aW, aX, aY, aZ, V int64
	var W, a0, a1, a2, a3, X int64
	var a4, a5, a6, a7, a8, s, a9, ba, t, Y, bb, bc, bd float64
	Z = m.G0
	b = Z - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aa-(b+480)) < 131073 {
		goto d
	}
	Fn8678(m, b+480)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 7 {
		goto j
	}
	e = u
k:
	if e == 0 {
		f = u
		goto l
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ac
l:
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[43])))
	if int32(uint32(l)>>16) != f {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + ad
	w = l & 65535
	x = w << 3
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	a5 = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a5
m:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aB
	y = 0
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC == 7 {
		goto n
	}
	g = y
o:
	if g == 0 {
		h = y
		goto p
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = af
p:
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[44])))
	if int32(uint32(n)>>16) != h {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + ag
	A = n & 65535
	B = A << 3
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	a7 = *(*float64)(unsafe.Add(a, uint32(z+B+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = a7
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	Fn10157(m, b+432, b+272, 125312, 3230016)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if aG != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_add(a8, float64(1))
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ak != 195 {
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aJ != 1 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ge(s, float64(0)) == 0 {
		goto c
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	C = c + base.I32_trunc_sat_f64_u(a9)
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(s, base.F64_convert_i32_s(al)) == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(s))+4)))
	p = 1
	t = base.F64_convert_i32_u(am)
t:
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if N != 1 {
		goto u
	}
	if base.F64_eq(Y, float64(124)) != 0 {
		goto g
	}
b:
	H = c + l1
	bd = *(*float64)(unsafe.Add(a, uint32(H)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bd
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn10157(m, b+400, b+192, 376, 3230160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	Fn8763(m, b+336, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	U = 4688305348770004992
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	aW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn9218(m, b+400, b+160, b+144, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn9870(m, b+400, b+112, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
v:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 2528
	return
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(a4)
	goto k
e:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = az
	Fn9162(m, b+400, b+304, 45304, 3229872)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
n:
	g = base.I32_trunc_sat_f64_u(a6)
	goto o
f:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	Fn9162(m, b+400, b+288, 245536, 3229944)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto q
r:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	Fn9558(m, b+416, b+256, b+240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
c:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	Fn9869(m, b+400, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ba = *(*float64)(unsafe.Add(a, uint32(b)+400))
	p = aO
	t = ba
	goto t
g:
	if p != 1 {
		goto w
	}
	if base.F64_ne(t, float64(125)) != 0 {
		goto b
	}
x:
	D = 0
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto y
	}
	i = D
z:
	if i == 0 {
		j = D
		goto A
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ao
A:
	if j == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[45])))
	if int32(uint32(o)>>16) != j {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + ap
	F = o & 65535
	G = F << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	bc = *(*float64)(unsafe.Add(a, uint32(E+G+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bc
i:
	q = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	O = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	P = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn9876(m, b+400, b+48, b+32, b+16, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
u:
	if base.I32_wrap_i64(N) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Y) != 124 {
		goto b
	}
	goto g
w:
	if base.I32_wrap_i64(p) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(t) != 125 {
		goto b
	}
	goto x
y:
	i = base.I32_trunc_sat_f64_u(bb)
	goto z
h:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	Fn9162(m, b+400, b+64, 265416, 3230088)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, H, I, J, K, L, g, h, N int32
	var O, n, f, P, o, Q, R, S, T, U, V, p, d, q, r, W int32
	var X, Y, Z int32
	var c, aa, ab, ac, ad, ae, af, ag, ah, e, ai, aj, ak, al, s, t int64
	var am, an, u, v, ao, ap, aq, ar, as, at, au, av, w, aw, x, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, aM int64
	var j, y, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, z int64
	var a2, a3, a4, a5, k, a6, l, a7 float64
	_ = H
	A = m.G0
	b = A - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+720)) < 131073 {
		goto b
	}
	Fn8678(m, b+720)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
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
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	Fn10157(m, b+688, b+432, 183536, 5019504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	Fn10157(m, b+672, b+416, 111736, 5019576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	Fn9900(m, b+656, b+400, b+384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = Fn10113(m, G+8386, l1)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	ai = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	Fn5615(m, b+704, b+368, l1, b+352, b+336, b+320)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if s == 0 {
		goto e
	}
	if s != 7 {
		goto c
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto c
	}
e:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
f:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ap
	K = Fn10129(m, b+288, 666728, 8)
	a = m.M
	if K == 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn10157(m, b+480, b+272, 593312, 5019720)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + l1
	a3 = *(*float64)(unsafe.Add(a, uint32(h)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a3
	w = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	Fn10157(m, b+608, b+256, 465008, 5019792)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	n = 3
	Fn9120(m, b+592, n)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	f = g + base.I32_trunc_sat_f64_u(a5)
	P = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(P)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693980203158863872
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4693980271878340608
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = a4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	if o != 0 {
		goto h
	}
	Q = Fn10115(m, 667456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(Q)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	Fn9394(m, b+480, b+240, 2423976, b+224)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aF
	Fn9870(m, b+576, b+208, b+192, b+176)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	Fn10157(m, b+560, b+160, 593496, 5019864)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	Fn10157(m, b+480, b+144, 128032, 5019936)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if i == 0 {
		goto j
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if i != 7 {
		j = i
		l = k
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		j = i
		l = k
		goto d
	}
j:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	Fn10157(m, b+480, b+128, 128032, 5020008)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+488))
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	j = aM
	l = a6
d:
	p = 3
	Fn9120(m, b+544, p)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = g + base.I32_trunc_sat_f64_u(a7)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(j)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693980959073107968
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if r != 0 {
		goto k
	}
	W = Fn10115(m, 667544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(W)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	Fn9394(m, b+480, b+112, 2424048, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	Fn9870(m, b+528, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	Fn9870(m, b+480, b+32, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2768
	return
a:
	return
c:
	am = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	Fn10157(m, b+480, b+304, 139696, 5019648)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	goto f
h:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto i
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto l
}
func Fn5650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, b, X, Y, Z, k, aa, s, ab, ac, ad, ae, t, af, ag, u int32
	var ah, f, i, ai, c, v, aj, ak, al, am, an, ao, ap, aq, ar int32
	var d, as, at, l, au, av, aw, ax, ay, n, w, az, aA, aB, aC, aD int64
	var j, x, y, aE, aF, z, A, aG, aH, aI, B, o, C, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, D, aS, aT, aU, aV, E, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, F, G, H, a4, p, I, J, K, a5, q, L, N int64
	var O, a6, r, P, Q, a7, a8, R, S, a9, ba, bb, bc, T int64
	var bd, be, bf, e, g, bg, h, bh, U, V float64
	W = m.G0
	b = W - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+560)) < 131073 {
		goto f
	}
	Fn8678(m, b+560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	Fn5651(m, b+544, l1, b+344)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	au = *(*int64)(unsafe.Add(a, uint32(b)+552))
	k = base.I32_wrap_i64(au)
	if uint32(k+-80) < 12 {
		j = l
		goto b
	}
	if k == 72 {
		j = 0
		goto b
	}
	if k == 195 {
		j = 0
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn9115(m, b+528, b+328)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ay
	Fn10116(m, b+312)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+528))
	s = base.I32_trunc_sat_f64_u(bd)
	n = *(*int64)(unsafe.Add(a, uint32(b)+536))
	w = n & 4294967295
	if w != 0 {
		goto m
	}
	if s == 0 {
		j = n
		goto b
	}
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	Fn9207(m, b+448, b+296)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	be = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Fn9207(m, b+512, b+280)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = n
	t = base.B2i32(w == 0) | base.B2i32(s != 0)
	o = aD
	e = be
n:
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	g = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if B != 0 {
		goto o
	}
	if t == 0 {
		goto p
	}
o:
	Fn10117(m)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	Fn9116(m, b+448, b+200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aM
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	u = ag + l1
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[50]))))
	bg = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aP
	Fn10157(m, b+448, b+184, 316048, 5270568)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aR
	D = *(*int64)(unsafe.Add(a, uint32(b)+456))
	h = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = b + 400
	i = b + 168
	ai = m.G0
	c = ai - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == 6 {
		goto q
	}
	if v != 33 {
		goto r
	}
	aS = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	Fn8721(m, c+32, c+16)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = aV
	Fn8779(m, f, c)
	a = m.M
g:
	m.G0 = c + 48
	E = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(E+-1) {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+400))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	Fn9878(m, b+448, b+264, b+248)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+448))
	Fn9878(m, b+512, b+232, b+216)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = j
	t = 0
	o = aI
	e = bf
	goto n
q:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = *(*float64)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+base.I32_trunc_sat_f64_u(bh))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[52]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(al)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+496, 4)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	Fn10157(m, b+480, b+136, 376, 5270640)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	Fn9306(m, b+448, b+120, b+104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	F = D + -1
	if 3 < uint64(F) {
		goto c
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto t
	}
	G = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(G) {
		goto u
	}
	H = G
v:
	p = H
j:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	I = o + -1
	if 3 < uint64(I) {
		goto d
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto w
	}
	J = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(J) {
		goto x
	}
	K = J
y:
	q = K
k:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	L = C + -1
	if 3 < uint64(L) {
		goto e
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto z
	}
	N = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(N) {
		goto A
	}
	O = N
B:
	r = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	P = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	Fn9895(m, b+464, b+88, b+72, b+56, 3, b+376)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	S = 4694205465603604480
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn5620(m, b+448, b+40, b+24, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2608
	return
s:
	if E == 0 {
		goto i
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	am = Fn10003(m, b+152)
	a = m.M
	if am == 0 {
		goto i
	}
	goto h
c:
	p = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto j
t:
	if base.F64_ge(h, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	a4 = Fn9997(m, h)
	a = m.M
	p = a4
	goto j
u:
	H = 9221120237041090560
	goto v
d:
	q = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto k
w:
	if base.F64_ge(e, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
D:
	a5 = Fn9997(m, e)
	a = m.M
	q = a5
	goto k
x:
	K = 9221120237041090560
	goto y
e:
	r = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
E:
	a6 = Fn9997(m, g)
	a = m.M
	r = a6
	goto l
A:
	O = 9221120237041090560
	goto B
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, d, h, G, H, I, J, K, i, j, L, e, N int32
	var O, k, P, Q, l, c, R, S, n, T, U, V, W, X, o, f int32
	var Y, p, Z, aa, ab, ac int32
	var g, q, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, r, s int64
	var t, ap, u, aq, ar, as, at, au, v, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, w, x, y, aO int64
	var aP, aQ, z, aR, aS, aT, aU, aV, aW, aX, A int64
	var aY, aZ, B, C, a0, a1, a2, a3, a4, a5 float64
	D = m.G0
	b = D - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = d + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	aY = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	Fn10157(m, b+576, b+288, 487464, 4545816)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn10157(m, b+544, b+272, 368, 4545888)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto c
	}
	B = float64(1)
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if I == 7 {
		goto e
	}
	C = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn10157(m, b+512, b+256, 368, 4545960)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if ak&4294967167 != 67 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4693347365497602048
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4681425292198150144
	i = 3
	Fn10143(m, b+448, i, b+400)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	j = Fn10106(m, 0, 2)
	a = m.M
	a1 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))))
	Fn9120(m, b+480, i)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = d + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(L)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(N)
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if k != 0 {
		goto i
	}
	P = Fn10115(m, 593776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(P)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	Fn9394(m, b+448, b+224, 2347440, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn10112(m, j, 0, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	l = 4
	Fn9120(m, b+464, l)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = d + base.I32_trunc_sat_f64_u(a3)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ap)
	S = 1864
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(S)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693346953180741632
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if n != 0 {
		goto k
	}
	T = Fn10115(m, 593816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(T)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn9394(m, b+448, b+176, 2347512, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9876(m, b+448, b+144, b+128, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn10157(m, b+592, b+80, 593888, 4546032)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aJ&4294967167 != 67 {
		goto m
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4693348602448183296
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
	Fn10143(m, b+560, 3, b+320)
	a = m.M
	o = 2
	Fn9120(m, b+448, o)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = d + base.I32_trunc_sat_f64_u(a4)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693348465009229824
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a5
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aQ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if p != 0 {
		goto o
	}
	Z = Fn10115(m, 593912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(Z)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn9394(m, b+448, b+48, 2347584, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
p:
	if aG != 0 {
		goto q
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	B = float64(0)
	goto d
e:
	C = B
	goto f
g:
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn9072(m, b+448, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto l
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn9072(m, b+448, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto p
q:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn9166(m, b+528, b+16, 368, b, 4546104, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2656
	return
}
func Fn5681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, d, h, G, H, I, J, K, i, j, L, e, N int32
	var O, k, P, Q, l, c, R, S, n, T, U, V, W, X, o, f int32
	var Y, p, Z, aa, ab, ac int32
	var g, q, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, r, s int64
	var t, ap, u, aq, ar, as, at, au, v, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, w, x, y, aO int64
	var aP, aQ, z, aR, aS, aT, aU, aV, aW, aX, A int64
	var aY, aZ, B, C, a0, a1, a2, a3, a4, a5 float64
	D = m.G0
	b = D - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = d + l1
	q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1120)))
	aY = *(*float64)(unsafe.Add(a, uint32(h)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ad
	Fn10157(m, b+576, b+288, 487464, 5105976)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	Fn10157(m, b+544, b+272, 368, 5106048)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto c
	}
	B = float64(1)
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if I == 7 {
		goto e
	}
	C = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	Fn10157(m, b+512, b+256, 368, 5106120)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if ak&4294967167 != 67 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4693347365497602048
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4681425292198150144
	i = 3
	Fn10143(m, b+448, i, b+400)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+456))
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	j = Fn10106(m, 0, 2)
	a = m.M
	a1 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))))
	Fn9120(m, b+480, i)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	e = d + base.I32_trunc_sat_f64_u(a2)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(L)
	N = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(N)
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if k != 0 {
		goto i
	}
	P = Fn10115(m, 674456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(P)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	Fn9394(m, b+448, b+224, 2429664, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn10112(m, j, 0, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	l = 4
	Fn9120(m, b+464, l)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	c = d + base.I32_trunc_sat_f64_u(a3)
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ap)
	S = 1864
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(S)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693346953180741632
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if n != 0 {
		goto k
	}
	T = Fn10115(m, 674496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(T)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	av = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn9394(m, b+448, b+176, 2429736, b+160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	Fn9876(m, b+448, b+144, b+128, b+112, b+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn10157(m, b+592, b+80, 593888, 5106192)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aJ&4294967167 != 67 {
		goto m
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4694041500932112384
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 0
	Fn10143(m, b+560, 3, b+320)
	a = m.M
	o = 2
	Fn9120(m, b+448, o)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	f = d + base.I32_trunc_sat_f64_u(a4)
	Y = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4693348465009229824
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a5
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aQ)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if p != 0 {
		goto o
	}
	Z = Fn10115(m, 674552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(Z)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn9394(m, b+448, b+48, 2429808, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
p:
	if aG != 0 {
		goto q
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	B = float64(0)
	goto d
e:
	C = B
	goto f
g:
	an = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	Fn9072(m, b+448, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto l
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn9072(m, b+448, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto p
q:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	Fn9166(m, b+528, b+16, 368, b, 5106264, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2656
	return
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, f, g, B, C, D, i, E, F, G, h, H, j int32
	var e, I, J, k, K, L, N, O, l, d, P, Q, n, R, S, T int32
	var U, V, W, X int32
	var c, o, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, p int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, q, r, s, ax int64
	var t, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, u, aJ, aK, aL int64
	var aM, aN, v, w, aO, aP, aQ, aR, aS, aT int64
	var aU, aV, x, aW, aX, aY, aZ, a0 float64
	y = m.G0
	b = y - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+624)) < 131073 {
		goto b
	}
	Fn8678(m, b+624)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1120)))
	aU = *(*float64)(unsafe.Add(a, uint32(g)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	Y = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Y
	Fn10157(m, b+592, b+336, 487464, 5276976)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	Fn10157(m, b+560, b+320, 368, 5277048)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if D == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
d:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn10157(m, b+528, b+304, 368, 5277120)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	Fn10157(m, b+512, b+288, 139696, 5277192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	G = Fn10129(m, b+272, 469880, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(G)
e:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ak
	h = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 37
	aW = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
	j = 3
	Fn9120(m, b+496, j)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+496))
	e = f + base.I32_trunc_sat_f64_u(aX)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(H)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(I)
	J = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	if k != 0 {
		goto f
	}
	K = Fn10115(m, 694904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(K)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	al = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	Fn9394(m, b+416, b+256, 2456808, b+240)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	Fn10112(m, h, 0, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+h))) = 1
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	Fn10157(m, b+480, b+208, 111736, 5277264)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if as&4294967167 != 67 {
		goto h
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
i:
	q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4694216735597789184
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4694216873036742656
	Fn10143(m, b+416, 3, b+368)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+424))
	l = 4
	Fn9120(m, b+448, l)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	d = f + base.I32_trunc_sat_f64_u(aZ)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ax)
	P = 18627
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(P)
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694215704805638144
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if n != 0 {
		goto j
	}
	R = Fn10115(m, 694976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(R)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	ay = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	Fn9394(m, b+416, b+176, 2456880, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn9876(m, b+416, b+144, b+128, b+112, b+96)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a0
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	Fn10157(m, b+416, b+80, 183536, 5277336)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn10157(m, b+416, b+64, 368, 5277408)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn10157(m, b+544, b+48, 3152, 5277480)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 2672
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	aV = *(*float64)(unsafe.Add(a, uint32(b)+560))
	i = base.I32_trunc_sat_f64_u(aV)
	if i != 0 {
		goto l
	}
	x = float64(0)
m:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = x
	if i == 0 {
		goto e
	}
	goto d
l:
	x = float64(1)
	goto m
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(k)
	goto g
h:
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	Fn9072(m, b+416, b+192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(n)
	goto k
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, h, c, j, g, K, L, N, l, O, P, Q, R int32
	var S, T, U, V, W, X, k, Y, n, Z, aa, ab, o, e, p, ac int32
	var ad int32
	var f, q, r, ae, af, ag, s, t, ah, ai, aj, ak, al, am, u, an int64
	var ao, ap, aq, ar, v, as, at, d, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, w, x, y, z, A, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, B, aR, aS, aT, aU, aV, aW, C, aX, aY, aZ int64
	var i, a0, a1, a2, D, a3, a4, a5, a6, a7, E, a8, F, G, a9, ba float64
	var bb float64
	_ = U
	H = m.G0
	b = H - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+656)) < 131073 {
		goto b
	}
	Fn8678(m, b+656)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	q = 37
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = i
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(j)
	g = h + j
	r = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	a0 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	Fn9067(m, b+592, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ag
	L = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if L != 4 {
		goto e
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	t = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	Fn9085(m, b+560, b+352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	l = base.B2i32(ah == 1)
f:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if ai != 1 {
		goto c
	}
	if l == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	D = base.F64_add(a1, a2)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = D
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = D
d:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ao
	Fn6058(m, b+640, Q, b+304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn10157(m, b+624, b+288, 162144, 5886600)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	v = 37
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a4
	as = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a5
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = at
	T = *(*int32)(unsafe.Add(a, _consts[3]))
	U = Fn10113(m, T+7589, l1)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	Fn6060(m, b+528, b+272, V, b+256, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	x = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	Fn9121(m, b+432, b+144, b+128, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aG
	E = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = E
	k = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(k)
	if uint32(k) < 3 {
		F = E
		n = k
		goto g
	}
	Fn10056(m, l1)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	F = a8
	n = Y
g:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = base.I64_extend_i32_u(n) & 255
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	Fn10157(m, b+608, b+96, 368, 5886672)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	Fn9901(m, b+432, b+80, b+64, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn10157(m, b+432, b+32, 368, 5886744)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	G = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = G
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	o = 3
	Fn9120(m, l0, o)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = h + base.I32_trunc_sat_f64_u(a9)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = G
	ba = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = ba
	aV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aV)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bb
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aW)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	if p != 0 {
		goto h
	}
	ac = Fn10115(m, 862888)
	a = m.M
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ac)
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9394(m, b+432, b+16, 2569488, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	m.G0 = b + 2704
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4607182418800017408
	l = 1
	goto f
c:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = am
	Fn9558(m, b+544, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	u = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a3
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto d
	}
	Fn10056(m, j)
	a = m.M
	goto d
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto i
}
func Fn7600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, q, c, f, V, g, j, W, r, s, t, X, Y int32
	var Z, aa, k, ab, ac, l, ad, ae, af, ag, u, h, ah, i, n, ai int32
	var v, w, x, aj, ak, al int32
	var d, am, an, ao, ap, o, p, y, z, aq, ar, as, at, A, au, av int64
	var B, C, aw, ax, ay, az, D, E, aA, aB, F, aC, G, aD, aE, H int64
	var aF, aG, I, aH, aI, J, K, e, L, N, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, O, P, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4 int64
	var a5, a6, Q, R, a7, a8, a9, ba float64
	S = m.G0
	b = S - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+656)) < 131073 {
		goto d
	}
	Fn8678(m, b+656)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	q = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if am == 7 {
		goto i
	}
	f = q
j:
	if f == 0 {
		g = q
		goto k
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = V
k:
	if g == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[66])))
	if int32(uint32(j)>>16) != g {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	r = c + W
	s = j & 65535
	t = s << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	a6 = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a6
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	Fn10157(m, b+592, b+384, 96544, 6252144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	Fn9870(m, b+624, b+368, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(A+-1) {
		goto m
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+624))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto f
	}
g:
	u = 0
	a9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aN == 7 {
		goto n
	}
	h = u
o:
	if h == 0 {
		i = u
		goto p
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ah
p:
	if i == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[67])))
	if int32(uint32(n)>>16) != i {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + ai
	w = n & 65535
	x = w << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	ba = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ba
q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn9876(m, b+528, b+80, b+64, b+48, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aY
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if al == 0 {
		goto r
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn10004(m, l0, b+16, b)
	a = m.M
s:
	m.G0 = b + 2704
	return
a:
	return
i:
	f = base.I32_trunc_sat_f64_u(a5)
	goto j
e:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	Fn9162(m, b+576, b+400, 521512, 4451136)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 6 {
		goto b
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a7) == 0) != 0 {
		goto b
	}
	if k|128 == 195 {
		goto b
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	C = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	Fn9293(m, b+608, b+304, b+288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
t:
	D = 4692707655888666624
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	aA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn9233(m, b+528, b+272, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aC
	l = base.I32_wrap_i64(F)
	if l < 6 {
		goto c
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(a8) == 0) != 0 {
		goto c
	}
	if l|128 == 195 {
		goto c
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	aD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	H = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn9293(m, b+576, b+240, b+224)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aI
	J = 4692707930766573568
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	Fn9233(m, b+560, b+208, b+192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	N = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn9118(m, b+464, b+176, b+160, b+144, b+128)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn10015(m, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if A == 0 {
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	aa = Fn10003(m, b+320)
	a = m.M
	if aa == 0 {
		goto g
	}
	goto f
b:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	goto t
c:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	goto u
n:
	h = base.I32_trunc_sat_f64_u(a9)
	goto o
h:
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	Fn9162(m, b+528, b+96, 521856, 4451208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto q
r:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto s
}
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, p, t, h, I, i, J, K, L, N, O, u, e int32
	var P, Q, R, v, S, T, U, V, j, k, w, W, X, Y, l, Z int32
	var x, aa, ab int32
	var d, y, g, ac, ad, z, ae, af, ag, ah, ai, f, aj, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, A, B, az, C int64
	var aA, aB, aC, aD, aE, D, aF, q, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, r, aQ, aR, aS, n, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3 int64
	var a4, E, o, c, a5, a6, a7, s, a8 float64
	_ = J
	F = m.G0
	b = F - 2544
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+480)) < 131073 {
		goto f
	}
	Fn8678(m, b+480)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = base.I32_trunc_sat_f64_u(a4)
	h = p + t
	I = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	E = float64(0)
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = base.B2i32(i != 72)
	g = y
	o = E
	c = E
j:
	if i != 72 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(K)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = c
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = z
	ae = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if ae != z {
		goto m
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_lt(c, a5) != 0 {
		goto g
	}
n:
	aQ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn10157(m, b+2528, b+288, 521608, 5517384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aS
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = a8
	if g&-129 != 67 {
		goto o
	}
	l = -32
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	if Z != base.I32_trunc_sat_f64_u(o) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71]))) = 0
q:
	x = l + 4
	if x != 0 {
		l = x
		goto p
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	aV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	Fn9870(m, b+2528, b+272, b+256, b+240)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aX
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto r
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a1
	Fn10004(m, l0, b+224, b+208)
	a = m.M
s:
	m.G0 = b + 2544
	return
a:
	return
k:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	Fn9872(m, b+448, b+336)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
g:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = c
	if i != 72 {
		goto t
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(e) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(e)) != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(P) <= uint32(e) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Q) <= uint32(e) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(p+R+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = f
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	az = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = az
	if base.I32_wrap_i64(B) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(t)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	Fn9424(m, b+400, b+96, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
w:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
d:
	j = Fn10049(m, I, 72)
	a = m.M
	k = p + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	Fn10109(m, j, w, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(j)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	aF = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn9495(m, b+2528, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	if g&4294967167 != 67 {
		goto x
	}
	if q&4294967167 != 67 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn10122(m, b+2528, b+16, b)
	a = m.M
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	r = aP
	s = a7
z:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = s
	g = r
	o = s
	c = base.F64_add(c, float64(1))
	goto j
m:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	N = Fn10149(m, b+320, b+304)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		goto n
	}
	goto g
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = A
	goto c
t:
	if i&-129 != 67 {
		goto A
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	Fn9060(m, b+2528, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	goto d
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto B
	}
	u = 0
C:
	e = u
	goto u
B:
	u = -1
	goto C
i:
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn9878(m, b+416, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
v:
	if f&4398046511104 != 0 {
		v = b + 2528
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
A:
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn9878(m, b+2528, b+192, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	goto d
e:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn9559(m, b+2528, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto y
x:
	if g != 1 {
		goto e
	}
	if q != 1 {
		goto e
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	r = 1
	s = base.F64_add(o, a6)
	goto z
r:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto s
}
func Fn8037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, I, ak, al, am, an, ao, ap, aq, J, K int32
	var e, y, z, A, ar, as, at, au, L, B, C, D, E, F, G int32
	var k, g, av, aw, ax, ay, az, aA, aB, l, N, H, i, aC, aD, aE int64
	var aF, O, P, aG, Q, d, aH, aI, aJ, aK, R, S, aL int64
	var f, T, aM, n, j, o, U, c, h, V, p, W, q, X, r, Y float64
	var s, Z, t, aa, u, ab, v, ac, w, ad, x, ae float64
	af = m.G0
	b = af - 2272
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = f
	if 1 < uint64(g+-1) {
		goto s
	}
	T = float64(0)
	if base.F64_gt(f, T)|base.F64_lt(f, T) == 1 {
		goto c
	}
	n = f
	l = g
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = l
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = N
	if l != N {
		o = n
		i = l
		goto d
	}
	j = n
u:
	if base.F64_ge(j, float64(9)) != 0 {
		goto v
	}
	e = 1
	c = j
	d = 1
	h = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	V = float64(0)
	if base.F64_gt(h, V)|base.F64_lt(h, V) != 0 {
		p = h
		goto w
	}
	if e == 0 {
		goto x
	}
	y = base.F64_eq(c, float64(32))
f:
	p = base.F64_convert_i32_u(y)
w:
	W = float64(0)
	if base.F64_gt(p, W)|base.F64_lt(p, W) != 0 {
		q = p
		goto y
	}
	if e == 0 {
		goto z
	}
	z = base.F64_eq(c, float64(160))
g:
	q = base.F64_convert_i32_u(z)
y:
	X = float64(0)
	if base.F64_gt(q, X)|base.F64_lt(q, X) != 0 {
		r = q
		goto A
	}
	if e == 0 {
		goto B
	}
	A = base.F64_eq(c, float64(5760))
h:
	r = base.F64_convert_i32_u(A)
A:
	Y = float64(0)
	if base.F64_gt(r, Y)|base.F64_lt(r, Y) != 0 {
		s = r
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4665729213955833856
	if e == 0 {
		goto D
	}
	if base.F64_ge(c, float64(8192)) == 0 {
		goto E
	}
	L = base.F64_le(c, float64(8202))
F:
	s = base.F64_convert_i32_u(L)
C:
	Z = float64(0)
	if base.F64_gt(s, Z)|base.F64_lt(s, Z) != 0 {
		t = s
		goto G
	}
	if e == 0 {
		goto i
	}
E:
	B = base.F64_eq(c, float64(8232))
j:
	t = base.F64_convert_i32_u(B)
G:
	aa = float64(0)
	if base.F64_gt(t, aa)|base.F64_lt(t, aa) != 0 {
		u = t
		goto H
	}
	if e == 0 {
		goto I
	}
	C = base.F64_eq(c, float64(8233))
k:
	u = base.F64_convert_i32_u(C)
H:
	ab = float64(0)
	if base.F64_gt(u, ab)|base.F64_lt(u, ab) != 0 {
		v = u
		goto J
	}
	if e == 0 {
		goto K
	}
	D = base.F64_eq(c, float64(8239))
l:
	v = base.F64_convert_i32_u(D)
J:
	ac = float64(0)
	if base.F64_gt(v, ac)|base.F64_lt(v, ac) != 0 {
		w = v
		goto L
	}
	if e == 0 {
		goto M
	}
	E = base.F64_eq(c, float64(8287))
m:
	w = base.F64_convert_i32_u(E)
L:
	ad = float64(0)
	if base.F64_gt(w, ad)|base.F64_lt(w, ad) != 0 {
		x = w
		goto N
	}
	if e == 0 {
		goto O
	}
	F = base.F64_eq(c, float64(12288))
n:
	x = base.F64_convert_i32_u(F)
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	ae = float64(0)
	if base.F64_gt(x, ae)|base.F64_lt(x, ae) != 0 {
		goto P
	}
	if e == 0 {
		goto Q
	}
	G = base.F64_eq(c, float64(65279))
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(G)
P:
	m.G0 = b + 2272
	return
a:
	return
p:
	e = J
	c = U
	d = Q
	h = base.F64_convert_i32_u(K)
	goto e
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	an = Fn10149(m, b+112, b+96)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if uint32(an) < 2 {
		goto R
	}
	e = 0
	c = o
	d = i
	h = float64(0)
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4621256167635550208
	o = f
	i = H
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	if base.I32_wrap_i64(g) != 195 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aj + base.I32_trunc_sat_f64_u(f)
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak < 1 {
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	j = base.F64_convert_i32_u(al)
	goto u
s:
	if g == 0 {
		H = 0
		goto q
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	ai = Fn10003(m, b+160)
	a = m.M
	if ai == 0 {
		H = g
		goto q
	}
	goto c
r:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn9869(m, b+2256, b+144, b+128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	n = aM
	l = aB
	goto t
v:
	J = 1
	U = j
	Q = 1
	K = base.F64_le(j, float64(13))
	goto p
R:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	O = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = O
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aG
	ap = Fn10149(m, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = 0
	U = o
	Q = i
	K = base.B2i32(ap < 1)
	goto p
x:
	if base.I32_wrap_i64(d) != 1 {
		y = 0
		goto f
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(c) == 32)
	goto f
z:
	if base.I32_wrap_i64(d) != 1 {
		z = 0
		goto g
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(c) == 160)
	goto g
B:
	if base.I32_wrap_i64(d) != 1 {
		A = 0
		goto h
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(c) == 5760)
	goto h
i:
	if base.I32_wrap_i64(d) != 1 {
		B = 0
		goto j
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(c) == 8232)
	goto j
D:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	ar = Fn10149(m, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 2 <= uint32(ar) {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	R = 4665734711513972736
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = R
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	at = Fn10149(m, b+16, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = base.B2i32(at < 1)
	goto F
I:
	if base.I32_wrap_i64(d) != 1 {
		C = 0
		goto k
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(c) == 8233)
	goto k
K:
	if base.I32_wrap_i64(d) != 1 {
		D = 0
		goto l
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(c) == 8239)
	goto l
M:
	if base.I32_wrap_i64(d) != 1 {
		E = 0
		goto m
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(c) == 8287)
	goto m
O:
	if base.I32_wrap_i64(d) != 1 {
		F = 0
		goto n
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(c) == 12288)
	goto n
Q:
	if base.I32_wrap_i64(d) != 1 {
		G = 0
		goto o
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(c) == 65279)
	goto o
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y int32
	var c, Z, aa, ab, ac, ad, ae, d, af, ag, e, ah, ai, aj, ak, al int64
	var f, g, h, am, an, ao, ap, i, aq, ar, j, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, l, n int64
	var o, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, p int64
	var aY, aZ, a0, a1, a2, q, r, s, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, t, u, v, bf, bg, bh, bi int64
	var w, x, bj, bk, bl, y, z float64
	A = m.G0
	b = A - 2688
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+624)) < 131073 {
		goto d
	}
	Fn8678(m, b+624)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	Fn9878(m, b+608, b+448, b+432)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	Fn8037(m, b+2672, b+416)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(d+-1) {
		goto g
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto e
	}
b:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn9878(m, b+560, b+320, b+304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	K = Fn10129(m, b+288, 127440, 1)
	a = m.M
	if K != 0 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn9878(m, b+544, b+272, b+256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	N = Fn10129(m, b+240, 127432, 1)
	a = m.M
	if N == 0 {
		goto i
	}
h:
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if k == 1 {
		l = k
		goto j
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	Fn9067(m, b+2672, b+224)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aI
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	l = aJ
j:
	if base.I32_wrap_i64(l) != 4 {
		goto k
	}
	n = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	Fn9085(m, b+528, b+208)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aN
	Fn9070(m, b+2672, 0, b+192, b+176)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aP
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
i:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	Fn9878(m, b+496, b+160, b+144)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	S = Fn10129(m, b+128, 127784, 1)
	a = m.M
	if S == 0 {
		goto m
	}
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if p == 1 {
		q = p
		goto n
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	Fn9067(m, b+2672, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a1
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	q = a2
n:
	if base.I32_wrap_i64(q) != 4 {
		goto o
	}
	r = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn9085(m, b+480, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	Fn9070(m, b+2672, 0, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a8
p:
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
m:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	Fn9878(m, b+2672, b+48, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	Fn8037(m, b+2672, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(v+-1) {
		goto q
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
r:
	m.G0 = b + 2688
	return
a:
	return
e:
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e == 1 {
		f = e
		goto s
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ai
	Fn9067(m, b+2672, b+384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ak
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	f = al
s:
	if base.I32_wrap_i64(f) != 4 {
		goto t
	}
	g = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	Fn9085(m, b+592, b+368)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	Fn9070(m, b+2672, 0, b+352, b+336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aq
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
g:
	if d == 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	F = Fn10003(m, b+400)
	a = m.M
	if F == 0 {
		goto b
	}
	goto e
t:
	bj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(bj, float64(1))
	j = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	bk = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(bk, float64(1))
	goto l
o:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	bl = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_add(bl, float64(1))
	goto p
c:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto r
q:
	if v == 0 {
		goto f
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	Y = Fn10003(m, b)
	a = m.M
	if Y == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ac, b, ad, ae, c, t, af, ag, ah, ai, aj, ak, u, i, al, j int32
	var k, am, v, w, x, an, ao, ap, aq, ar int32
	var y, z, as, at, au, A, B, av, aw, ax, ay, C, D, E, F, G int64
	var az, l, H, I, J, K, aA, n, L, N, O, P, aB, o, Q, R int64
	var S, T, aC, p, U, V, W, X, aD, q, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, r, s, Y, Z, aS, aT, aU, aV int64
	var aa, ab, aW, aX int64
	var aY, d, e, f, g, h, aZ, a0 float64
	ac = m.G0
	b = ac - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+480)) < 131073 {
		goto g
	}
	Fn8678(m, b+480)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(l1)
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = c + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	aY = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	as = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	Fn10157(m, b+432, b+264, 376, 2973120)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = au
	Fn8763(m, b+400, b+248)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	B = 4687680413848567808
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	av = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	Fn9218(m, b+416, b+232, b+216, b+200)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = C
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	F = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(F) {
		goto p
	}
	G = F
q:
	l = G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	e = *(*float64)(unsafe.Add(a, uint32(l4)))
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto c
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	J = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(J) {
		goto s
	}
	K = J
t:
	n = K
i:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto d
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto u
	}
	O = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(O) {
		goto v
	}
	P = O
w:
	o = P
j:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	R = Q + -1
	if 3 < uint64(R) {
		goto e
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto x
	}
	S = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(S) {
		goto y
	}
	T = S
z:
	p = T
k:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	U = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	V = U + -1
	if 3 < uint64(V) {
		goto f
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto A
	}
	W = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(W) {
		goto B
	}
	X = W
C:
	q = X
l:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	aF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	Fn9895(m, l0, b+184, b+168, b+152, 5, b+328)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	Fn10157(m, b+464, b+136, 97528, 2973192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	ak = Fn10129(m, b+120, 102472, 24)
	a = m.M
	if ak == 0 {
		goto D
	}
	u = 0
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aO == 7 {
		goto E
	}
	i = u
F:
	if i == 0 {
		j = u
		goto G
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
G:
	if j == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[72])))
	if int32(uint32(k)>>16) != j {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	v = c + am
	w = k & 65535
	x = w << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	a0 = *(*float64)(unsafe.Add(a, uint32(v+x+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = a0
n:
	r = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = r
	Y = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn9876(m, b+312, b+88, b+72, b+56, b+40)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
H:
	m.G0 = b + 2528
	return
a:
	return
b:
	l = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto I
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
I:
	az = Fn9997(m, d)
	a = m.M
	l = az
	goto h
p:
	G = 9221120237041090560
	goto q
c:
	n = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
J:
	aA = Fn9997(m, e)
	a = m.M
	n = aA
	goto i
s:
	K = 9221120237041090560
	goto t
d:
	o = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
u:
	if base.F64_ge(f, float64(0)) == 0 {
		goto K
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
K:
	aB = Fn9997(m, f)
	a = m.M
	o = aB
	goto j
v:
	P = 9221120237041090560
	goto w
e:
	p = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
x:
	if base.F64_ge(g, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	aC = Fn9997(m, g)
	a = m.M
	p = aC
	goto k
y:
	T = 9221120237041090560
	goto z
f:
	q = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
A:
	if base.F64_ge(h, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
M:
	aD = Fn9997(m, h)
	a = m.M
	q = aD
	goto l
B:
	X = 9221120237041090560
	goto C
N:
	Fn10017(m, 42, 96824)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == 0 {
		goto N
	}
	aa = 2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn9166(m, b+448, b+24, 128088, b+8, 2973336, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto H
E:
	i = base.I32_trunc_sat_f64_u(aZ)
	goto F
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn9162(m, b+312, b+104, 244464, 2973264)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var C, a, D, E, f, j, F, G, H, I, J, K, L, k, g, N int32
	var O, P, Q, R, S, T, U, V, W, X, d, e, l, n, Y, Z int32
	var aa int32
	var c, o, ab, ac, ad, ae, af, ag, ah, ai, aj, p, ak, al, am, an int64
	var ao, ap, aq, ar, q, r, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, s, aI, aJ, aK, aL, t, aM, aN, aO, h int64
	var i, aP, aQ, aR, aS, aT, aU, aV, aW, u, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, v int64
	var ba, w, x, y, z, A, B, bb float64
	C = m.G0
	a = C - 2720
	m.G0 = a
	if 33030144 <= uint32(a+672) {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(D-(a+672)) < 131073 {
		goto e
	}
	Fn8678(m, a+672)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 37
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	j = f + l1
	o = int64(*(*uint8)(unsafe.Add(b, uint32(j)+192)))
	ba = *(*float64)(unsafe.Add(b, uint32(j)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = o
	ab = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ab
	Fn10157(m, a+624, a+464, 109800, 3705864)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ad
	Fn10157(m, a+608, a+448, 317016, 3705936)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aj
	Fn9870(m, a+528, a+432, a+416, a+400)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+536))
	if 1 < uint64(p+-1) {
		goto g
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+528))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto f
	}
b:
	aA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aB
	Fn10157(m, a+656, a+256, 428544, 3706224)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aD
	Fn10157(m, a+640, a+240, 108824, 3706296)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aH
	Fn9881(m, a+512, a+224, a+208)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+520))
	if 1 < uint64(s+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(b, uint32(a)+512))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto d
	}
c:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 2720
	return
a:
	return
f:
	am = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = am
	an = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = an
	Fn10157(m, a+592, a+368, 317016, 3706008)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+600))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ap
	Fn10157(m, a+576, a+352, 131176, 3706080)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ar
	Fn10157(m, a+560, a+336, 214592, 3706152)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+576))
	q = *(*int64)(unsafe.Add(b, uint32(a)+568))
	z = *(*float64)(unsafe.Add(b, uint32(a)+560))
	r = *(*int64)(unsafe.Add(b, uint32(a)+584))
	if r != 1 {
		goto i
	}
	if q != 1 {
		goto b
	}
	if base.F64_ne(y, z) != 0 {
		goto b
	}
	goto c
g:
	if p == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = al
	I = Fn10003(m, a+384)
	b = m.M
	if I == 0 {
		goto b
	}
	goto f
i:
	k = base.I32_wrap_i64(q)
	g = base.I32_wrap_i64(r)
	if g&-129 != 67 {
		goto j
	}
	if k&-129 == 67 {
		goto k
	}
j:
	if g != k {
		goto b
	}
	if g != 4 {
		goto l
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = av
	N = Fn10146(m, a+320, a+304)
	b = m.M
	if N != 0 {
		goto b
	}
	goto c
k:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = az
	O = Fn10130(m, a+288, a+272)
	b = m.M
	if O != 0 {
		goto c
	}
	goto b
l:
	if base.I32_trunc_sat_f64_u(y) != base.I32_trunc_sat_f64_u(z) {
		goto b
	}
	goto c
d:
	aK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aL
	Fn10157(m, a+496, a+176, 431216, 3706368)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = t
	aM = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aM
	if base.I32_wrap_i64(t) != 72 {
		goto m
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+656))
	U = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(bb))+12))
	if U == 0 {
		goto n
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aO
	Fn10157(m, a+496, a+96, 111680, 3706440)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = h
	aP = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	aR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aS
	Fn9870(m, a+496, a+80, a+64, a+48)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aU
	goto c
h:
	if s == 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aJ
	S = Fn10003(m, a+192)
	b = m.M
	if S != 0 {
		goto c
	}
	goto d
m:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a3
	Fn10157(m, a+544, a+160, 111680, 6213480)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a9
	Fn9870(m, a+496, a+144, a+128, a+112)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
n:
	X = int32(*(*uint8)(unsafe.Add(b, _consts[23])))
	d = Fn10049(m, X, 72)
	b = m.M
	e = f + d
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 2
	l = 16
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d + l
	n = 0
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	aV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aW
	Fn10109(m, d, n, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = base.F64_convert_i32_u(d)
	u = 72
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	aX = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = aZ
	Fn9301(m, a+496, a+l, a)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a1
	goto c
}
func Fn8366(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, n, d, e, S, f, i, T, o int32
	var p, q, U, r, g, V, h, j, W, s, t, u, X, Y, Z, aa int32
	var ab, ac, ad, k, l, ae, af int32
	var c, v, w, ag, ah, x, ai, aj, y, z, ak, al, A, am, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, B, ay, az, aA, C, aB, aC int64
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var D, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9 int64
	var E, F, G, H, ba, bb, bc, bd, I, J float64
	K = m.G0
	b = K - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	c = 0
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
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	w = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = w
	Fn9906(m, b+464, b+368, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(x+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+464))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto e
	}
f:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	z = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	Fn9906(m, b+576, b+320, b+304)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(A+-1) {
		goto l
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+576))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto g
	}
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
m:
	m.G0 = b + 2640
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto m
k:
	if x == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	P = Fn10003(m, b+336)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
g:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto n
	}
	e = n
o:
	if e == 0 {
		f = n
		goto p
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = S
p:
	if f == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[73])))
	if int32(uint32(i)>>16) != f {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	o = d + T
	p = i & 65535
	q = p << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	bb = *(*float64)(unsafe.Add(a, uint32(o+q+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bb
q:
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	r = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto r
	}
	g = r
s:
	if g == 0 {
		h = r
		goto t
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = V
t:
	if h == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[74])))
	if int32(uint32(j)>>16) != h {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	s = d + W
	t = j & 65535
	u = t << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	bd = *(*float64)(unsafe.Add(a, uint32(s+u+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bd
u:
	B = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	ay = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ay
	if base.I32_wrap_i64(B) != 6 {
		goto v
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	Fn8778(m, b+400, b+176)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(C+-1) {
		goto w
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+400))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto c
	}
j:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	k = Fn10049(m, ad, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(k)
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	Fn9302(m, b+512, b+80, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
x:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
y:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	Fn9870(m, b+416, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	goto b
l:
	if A == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = an
	R = Fn10003(m, b+288)
	a = m.M
	if R == 0 {
		goto b
	}
	goto g
n:
	e = base.I32_trunc_sat_f64_u(ba)
	goto o
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	Fn9162(m, b+416, b+272, 306256, 3523992)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(bc)
	goto s
i:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ax
	Fn9162(m, b+416, b+256, 307384, 3524064)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto u
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	Fn10157(m, b+480, b+240, 207472, 6208008)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	Fn9870(m, b+528, b+224, b+208, b+192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto y
c:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn10157(m, b+496, b+144, 207472, 3524136)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9870(m, b+512, b+128, b+112, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto x
w:
	if C == 0 {
		goto j
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	Y = Fn10003(m, b+160)
	a = m.M
	if Y == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn8737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, ae, af, ag, ah, ai, w, f, x, aj, ak, al, am, an, ao, ap int64
	var aq, ar, as, y, z, at, au, A, B, av, aw, C, D, ax, ay, az int64
	var aA, aB, E, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var F, aP, aQ, aR, G, aS, aT, aU, aV, aW int64
	var aX, b, aY, l, d, e, j, aZ, a0, H, I, J, a1, g, a2, a3 int32
	var K, L, p, N, a4, a5, a6, O, P, h, Q, R, S, T, a7, U int32
	var V, a8, W, X, a9, ba, bb, Y, bc, bd, q, be, bf, bg, r, bh int32
	var bi, Z, bj, bk, bl, n, s, t, u, aa, ab, bm, bn, v, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, i, o, k, bA, ac, ad float64
	c = 0
	aX = m.G0
	b = aX - 512
	m.G0 = b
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
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY != 72 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(by)
	e = l + d
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j < 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(d)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aZ < j {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	Fn9319(m, b+496, b+320)
	a = m.M
	bz = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_ne(bz, float64(0)) != 0 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	Fn9320(m, b+496, b+304)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto f
	}
	J = base.I32_trunc_sat_f64_s(i)
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
m:
	if uint32(a1) <= uint32(g) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a2) <= uint32(g) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(l+a3+g<<3)))
	if ai == 0 {
		goto e
	}
	K = 1
	L = g + K
	if L < g {
		goto n
	}
	p = L
o:
	if p < j {
		g = p
		goto m
	}
	N = K
p:
	if N&J == 0 {
		goto c
	}
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 != 0 {
		goto r
	}
q:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = w
d:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	P = Fn10111(m, d, j)
	a = m.M
	h = j + -1
	Q = h << 3
	if Q == 0 {
		goto s
	}
	R = 2147483647
	if uint32(P) < uint32(R) {
		goto t
	}
	S = R
u:
	T = l + S
	base.MemoryCopy(m, T, T+8, Q)
s:
	if d == 0 {
		goto b
	}
	a7 = 0
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	if U == a7 {
		goto b
	}
	V = int32(uint32(d) >> 4)
	if uint32(d) < uint32(U) {
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[76]))
	W = int32(uint32(d) >> 5)
	X = a8 + W&134217472 + W&224
	al = *(*int64)(unsafe.Add(a, uint32(X)))
	am = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if al&(int64(1)<<(uint(base.I64_extend_i32_u(V))%64))&(am^-1) == 0 {
		goto w
	}
v:
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(d)>>9)))) = uint8(ba)
w:
	bb = *(*int32)(unsafe.Add(a, _consts[78]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bb+V))))
	if Y == 72 {
		goto b
	}
	if Y == 246 {
		goto b
	}
	bc = 72
	bd = *(*int32)(unsafe.Add(a, _consts[79]))
	q = int32(uint32(d) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+q))))
	switch be + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	s = n + d
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(t) <= uint32(h) {
		v = n
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(u) <= uint32(h) {
		v = n
		goto g
	}
	if uint32(t) < uint32(u) {
		goto z
	}
	aa = u
A:
	ab = (aa - h) << 3
	if ab == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	base.MemoryFill(m, n+bm+h<<3, int32(0), ab)
B:
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bn
g:
	*(*int32)(unsafe.Add(a, uint32(v+d))) = h
	an = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
h:
	m.G0 = b + 512
	return
c:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	Fn8723(m, b+448, b+288)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	Fn9188(m, b+496, b+272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_ne(o, float64(0)) != 0 {
		goto C
	}
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn9236(m, b+496, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(l0))) = A
		goto h
	}
a:
	return
f:
	if base.F64_lt(i, float64(0)) != 0 {
		goto D
	}
	H = 2147483647
E:
	if base.F64_ne(i, i) != 0 {
		goto F
	}
	I = H
G:
	J = I
	goto l
D:
	H = -2147483648
	goto E
F:
	I = 0
	goto G
e:
	N = 0
	goto p
n:
	p = 2147483647
	goto o
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+a6)))
	if f == 0 {
		x = 0
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
		goto d
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
		goto d
	}
	if f&4398046511104 != 0 {
		O = b + 496
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
t:
	S = P
	goto u
i:
	bl = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*uint8)(unsafe.Add(a, uint32(bl+int32(uint32(d)>>4)))) = uint8(bc)
	goto b
y:
	if d&8191 != 0 {
		goto b
	}
	goto i
x:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	r = bg + q*12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if bh&8 == bf {
		Z = q
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Z = bi
H:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	bk = base.I32_rem_u_s(d-Z<<13, bj)
	if bk == 0 {
		goto i
	}
	goto b
z:
	aa = t
	goto A
C:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = B
	av = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aw
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	Fn9193(m, b+432, b+256, b+240)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if base.F64_gt(o, float64(1)) == 0 {
		goto I
	}
	k = float64(1)
J:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = k
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	Fn9189(m, b+496, b+224, b+208)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_add(k, float64(-1))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	bA = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_eq(bA, float64(0)) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = k
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	aC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aE
	Fn9193(m, b+368, b+160, b+144)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn9210(m, b+496, b+128, b+112, b+96)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
j:
	ac = base.F64_add(k, float64(1))
	if base.F64_lt(ac, o) != 0 {
		k = ac
		goto J
	}
I:
	ad = base.F64_add(o, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ad
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	Fn8735(m, b+496, b+80, b+64)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ad
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn9236(m, b+496, b+48, b+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto h
K:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	Fn8735(m, b+496, b+192, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, R, S, T, U, v, w, x, V, W, X, Y, Z, y, aa, z int64
	var f, ab, ac, ad, ae, A, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var B, ap, aq, g, ar, as, at, au, C, av, aw, ax, ay, az, aA, aB int64
	var aC, D, aD, aE, aF int64
	var aG, b, E, aH, aI, aJ, F, n, h, o, aK, G, aL, H, I, i int32
	var aM, aN, aO, J, aP, K, l, aQ, L, j, aR, aS, aT, N, aU, aV int32
	var aW, aX int32
	var aY, p, aZ, a0, O, q, a1, c, r, k, P, e, s, t, u, Q float64
	d = 0
	aG = m.G0
	b = aG - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 6 {
		goto l
	}
	if E != 0 {
		goto g
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aY) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4680912370023792640
l:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	Fn8723(m, l0, b+304)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	Fn9188(m, b+432, b+288)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = p
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	Fn9211(m, b+336, b+272, b+256, b+240, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 72
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	F = base.I32_trunc_sat_f64_u(aZ)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(F)
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	h = n + F
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK != 72 {
		k = float64(0)
		goto b
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = base.I32_trunc_sat_f64_u(a0)
	O = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = O
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	Fn9320(m, b+336, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = float64(0)
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.F64_eq(a1, q) != 0 {
		k = q
		goto b
	}
	if o < 1 {
		k = q
		goto b
	}
	c = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = O
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = c
	H = base.F64_gt(c, float64(-1)) & base.F64_lt(c, float64(4.294967296e+09))
	if H != 1 {
		goto n
	}
	i = base.I32_trunc_sat_f64_u(c)
o:
	if 2147483646 < uint32(i) {
		goto h
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aM) <= uint32(i) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aN) <= uint32(i) {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int64)(unsafe.Add(a, uint32(n+aO+i<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
d:
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ag
q:
	if H == 0 {
		goto r
	}
	l = base.I32_trunc_sat_f64_u(c)
s:
	if 2147483646 < uint32(l) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn10112(m, G, l, b+112)
	a = m.M
t:
	r = base.F64_add(c, float64(1))
	if base.F64_lt(r, base.F64_convert_i32_s(o)) != 0 {
		c = r
		goto m
	}
	k = r
b:
	P = base.F64_convert_i32_s(o)
	if base.F64_lt(k, P) == 0 {
		t = k
		goto u
	}
	e = k
v:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	if base.F64_gt(e, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto j
	}
	j = base.I32_trunc_sat_f64_u(e)
w:
	if 2147483646 < uint32(j) {
		goto k
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aR) <= uint32(j) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aS) <= uint32(j) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+aT+j<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aw
y:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn9210(m, b+336, b+64, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = base.F64_add(e, float64(1))
	if base.F64_lt(s, P) != 0 {
		e = s
		goto v
	}
	t = s
u:
	if base.F64_lt(t, p) == 0 {
		goto z
	}
	u = t
A:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = u
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn8735(m, b+336, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = base.F64_add(u, float64(1))
	if base.F64_lt(Q, p) != 0 {
		u = Q
		goto A
	}
z:
	m.G0 = b + 448
	return
g:
	Fn10017(m, 42, 52040)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto B
	}
	I = 0
C:
	i = I
	goto o
B:
	I = -1
	goto C
c:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = A
	goto d
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn9290(m, b+352, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto q
p:
	if f&4398046511104 != 0 {
		J = b + 336
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
r:
	if base.F64_gt(c, float64(0)) != 0 {
		goto D
	}
	K = 0
E:
	l = K
	goto s
D:
	K = -1
	goto E
i:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn9292(m, b+336, b+160, b+144, b+128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
j:
	if base.F64_gt(e, float64(0)) != 0 {
		goto F
	}
	L = 0
G:
	j = L
	goto w
F:
	L = -1
	goto G
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = C
	goto f
k:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	Fn9290(m, b+368, b+96, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto y
x:
	if g&4398046511104 != 0 {
		N = b + 336
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
}
func Fn8995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, e, q, W, X, r, Y, s, f, t, n, Z, aa, ab, u int64
	var v, w, ac, ad, x, g, y, z, A, B, h, C, D, E, ae, af int64
	var ag, ah, ai, aj, ak, al, F, i, G, H, am, I, an, ao, J, K int64
	var ap, aq, L, ar, as, at, au int64
	var av, b, j, N, c, aw, ax, ay, O, P, az, o, aA, aB, aC, Q int32
	var aD, k, aE, aF, R, aG, l, aH, aI, S, aJ, aK, aL, aM, T, aN int32
	var aO, aP, U, V, aQ float64
	d = 0
	av = m.G0
	b = av - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(aO)
	c = j + N
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aw) < 3 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ax) {
		goto j
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
a:
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	aP = *(*float64)(unsafe.Add(a, uint32(b)+336))
	P = base.I32_trunc_sat_f64_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(P)
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Fn9207(m, b+320, b+176)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	o = j + P
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aA) < 3 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 2 < uint32(aB) {
		goto l
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	if 1 < uint64(n+-1) {
		goto m
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+336))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto g
	}
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ad
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 4 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(aE) {
		goto o
	}
n:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	l = k
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	if uint32(l) < 5 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aH) {
		goto q
	}
p:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	ae = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn8979(m, b+288, b+128, b+112, b+96, b+80)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aK) < 5 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(aL) {
		goto s
	}
r:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	am = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	if base.I32_wrap_i64(H) != 4 {
		goto t
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	an = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	J = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	Fn9070(m, b+272, 0, b+32, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
u:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+336))
	Fn10112(m, base.I32_trunc_sat_f64_u(aQ), 4, b)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
v:
	m.G0 = b + 368
	return
j:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+ay)+16))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
		goto a
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
		goto a
	}
	if e&4398046511104 != 0 {
		O = b + 240
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto a
f:
	return
l:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aC)+16))
	if f == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		Q = b + 240
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
g:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	v = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn10112(m, N, 0, b+144)
	a = m.M
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto v
m:
	if n == 0 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	aD = Fn10003(m, b+160)
	a = m.M
	if aD == 0 {
		goto h
	}
	goto g
o:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aF)+24))
	if g == 0 {
		y = 0
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
		l = k
		goto c
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = g
		l = k
		goto c
	}
	if g&4398046511104 != 0 {
		R = b + 240
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		aG = *(*int32)(unsafe.Add(a, uint32(c)))
		l = aG
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	l = k
	goto c
q:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aI)+32))
	if h == 0 {
		C = 0
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		S = b + 240
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
s:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aM)+32))
	if i == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = G
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		T = b + 240
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
t:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn10147(m, b+272, b+64, b+48)
	a = m.M
	goto u
}
func Fn9273(m *base.Module) int32 {
	a := m.M
	var a2, a3, b, c, B, a4, a5, a6, a7, a8, a9, ba, J, K, bb, C int32
	var bc, bd, D, be, L, bf, bg, j, bh, N, E, bi, O, k, bj, bk int32
	var P, Q, bl, bm, bn, R, S, T, bo, bp, bq, U, F, br, bs, l int32
	var bt, V, G, bu, W, n, bv, bw, X, Y, bx, Z, by, aa, bz, ab int32
	var bA, bB, o, bC, bD, bE, bF, bG, bH, bI, ac, f, p, bJ, bK, bL int32
	var bM, bN, bO, bP, ad, ae, bQ, bR, af, bS, q, ag, x, r, bT, bU int32
	var bV, bW, bX, bY, bZ, ah, y, ai, g, b0, b1, b2, aj, b3, b4, b5 int32
	var ak, al, am, an, ao, ap, aq, ar, b6, b7, s, b8, as, H, b9, at int32
	var t, ca, cb, au, av, cc, cd, ce, aw, ax, ay, az, cf, cg, ch, ci int32
	var aA, aB, cj, aC, ck, cl, cm, cn, co, cp, aD, cq, cr, cs, aE, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, z, cD, cE, I int32
	var cF, cG, cH, cI, u, aF, aG, cJ, v, aH, aI, cK, cL, cM, cN, cO float64
	var cP, cQ, aJ, cR, cS, cT, A, cU, e, cV, d, w, aK, aL, cW, cX float64
	var cY, aM, aN, aO float64
	var cZ, aP, c0, aQ, h, i, c1, aR, aS, aT, aU, aV, aW, c2, c3, c4 int64
	var c5, c6, c7, aX, c8, aY, aZ, a0, a1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a5, a8, bb, bf, bl, bm, bo, br, bx, by, bA, bD, bG, bK, bN
	_, _, _, _, _, _, _, _, _ = bU, bX, b6, cc, cd, cf, ch, ci, cp
	a2 = 0
	a3 = m.G0
	b = a3 - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[81])) = 1
	*(*int64)(unsafe.Add(a, _consts[82])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	B = *(*int32)(unsafe.Add(a, _consts[84]))
	if B <= c {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a4 <= c {
		J = -1
		goto i
	}
	cF = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(cF, float64(0)) != 0 {
		goto A
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*float64)(unsafe.Add(a, _consts[86]))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(cG)+c<<1)+4)))
	K = a7
B:
	switch K + -91 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
z:
	cw = Fn9272(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	I = cw
j:
	m.G0 = b + 224
	return I
c:
	I = -2
	goto j
d:
	*(*int32)(unsafe.Add(a, _consts[83])) = z
	cD = Fn9271(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	I = cD
	goto j
E:
	*(*int32)(unsafe.Add(a, _consts[83])) = o
	if 99 < f {
		goto F
	}
	switch f + -83 {
	case 0, 4:
		goto e
	case 1, 2, 3:
		goto f
	default:
	}
	if f == 68 {
		goto e
	}
f:
	if f&-33 != 80 {
		z = c
		goto d
	}
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cz&144 == cy {
		z = c
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[83])) = c + 2
	cA = Fn9251(m, f)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if -1 < cA {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, _consts[83]))
	z = cC + -1
	goto d
D:
	o = c + 1
	if B <= o {
		z = c
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, _consts[84]))
	if bC <= o {
		ac = -1
		goto k
	}
	cL = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto G
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	cM = *(*float64)(unsafe.Add(a, _consts[86]))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(cM)+o<<1)+4)))
	f = bF
H:
	if f != 113 {
		goto E
	}
	p = c + 2
	*(*int32)(unsafe.Add(a, _consts[83])) = p
	if B <= p {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[84]))
	if bJ <= p {
		ad = -1
		goto m
	}
	cO = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(cO, float64(0)) != 0 {
		goto I
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*float64)(unsafe.Add(a, _consts[86]))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bL+base.I32_trunc_sat_f64_u(cP)+p<<1)+4)))
	ae = bM
J:
	if ae != 123 {
		goto l
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = c + 3
	bR = Fn10106(m, bQ, 4)
	a = m.M
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	bS = *(*int32)(unsafe.Add(a, _consts[84]))
	if bS <= af {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = af
	x = bR
K:
	aJ = base.F64_convert_i32_u(x)
	r = ag
L:
	bT = *(*int32)(unsafe.Add(a, _consts[84]))
	if bT <= r {
		ah = -1
		goto n
	}
	cR = *(*float64)(unsafe.Add(a, _consts[85]))
	if base.F64_eq(cR, float64(0)) != 0 {
		goto M
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	cS = *(*float64)(unsafe.Add(a, _consts[86]))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV+base.I32_trunc_sat_f64_u(cS)+r<<1)+4)))
	y = bW
N:
	if y == -1 {
		goto g
	}
	if y&-2 != 124 {
		goto O
	}
	ai = 1
	*(*int32)(unsafe.Add(a, _consts[83])) = r + ai
	g = q + x
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b0 != ai {
		goto P
	}
	A = float64(0)
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b1 == 0 {
		e = A
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int64)(unsafe.Add(a, uint32(q+b2)))
	if h == 0 {
		e = float64(0)
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto Q
	}
	e = base.F64_reinterpret_i64(h)
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b3 == 0 {
		d = A
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b4 == 0 {
		d = A
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int64)(unsafe.Add(a, uint32(q+b5)))
	if i == 0 {
		d = A
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	d = base.F64_reinterpret_i64(i)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	an = base.I32_trunc_sat_f64_s(e)
S:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aq = base.I32_trunc_sat_f64_s(d)
T:
	ar = b + 208
	b6 = 0
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	b8 = *(*int32)(unsafe.Add(a, _consts[88]))
	as = (b8 + 1) << 3
	H = *(*int32)(unsafe.Add(a, _consts[89]))
	if as <= H {
		goto U
	}
	if H != 0 {
		goto V
	}
	w = float64(4096)
W:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto q
	}
	at = base.I32_trunc_sat_f64_s(w)
X:
	t = at
Y:
	if t < as {
		t = t << 1
		goto Y
	}
	Fn8829(m, s, t)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(s)))
	aL = *(*float64)(unsafe.Add(a, _consts[90]))
	if base.F64_eq(aL, float64(0)) != 0 {
		goto r
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[88]))
	au = cb << 3
	if au == ca {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, av+base.I32_trunc_sat_f64_u(aK), av+base.I32_trunc_sat_f64_u(aL), au)
r:
	*(*int64)(unsafe.Add(a, _consts[91])) = c1
	cc = 0
	*(*float64)(unsafe.Add(a, _consts[90])) = aK
	*(*int32)(unsafe.Add(a, _consts[89])) = t
U:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(ar))) = aR
	m.G0 = s + 16
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[88]))
	cW = *(*float64)(unsafe.Add(a, _consts[90]))
	aw = ce<<3 + base.I32_trunc_sat_f64_u(cW)
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto Z
	}
	ay = ax
aa:
	az = q + ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(az))) = an
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cg + 1
s:
	if y != 125 {
		goto ab
	}
	goto c
C:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = c + 1
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = Fn9274(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cI = *(*float64)(unsafe.Add(a, _consts[92]))
	D = C + bc*24 + base.I32_trunc_sat_f64_u(cI)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if be != 3 {
		goto ac
	}
	L = b + 208
	bf = 0
	bg = m.G0
	j = bg - 16
	m.G0 = j
	bh = *(*int32)(unsafe.Add(a, _consts[88]))
	N = (bh + 1) << 3
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	if N <= E {
		goto ad
	}
	if E != 0 {
		goto ae
	}
	u = float64(4096)
af:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto t
	}
	O = base.I32_trunc_sat_f64_s(u)
ag:
	k = O
ah:
	if k < N {
		k = k << 1
		goto ah
	}
	Fn8829(m, j, k)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aF = *(*float64)(unsafe.Add(a, uint32(j)))
	aG = *(*float64)(unsafe.Add(a, _consts[90]))
	if base.F64_eq(aG, float64(0)) != 0 {
		goto u
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[88]))
	P = bk << 3
	if P == bj {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, Q+base.I32_trunc_sat_f64_u(aF), Q+base.I32_trunc_sat_f64_u(aG), P)
u:
	*(*int64)(unsafe.Add(a, _consts[91])) = cZ
	bl = 0
	*(*float64)(unsafe.Add(a, _consts[90])) = aF
	*(*int32)(unsafe.Add(a, _consts[89])) = k
ad:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(L))) = aP
	m.G0 = j + 16
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[88]))
	cJ = *(*float64)(unsafe.Add(a, _consts[90]))
	R = bn<<3 + base.I32_trunc_sat_f64_u(cJ)
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto ai
	}
	T = S
aj:
	*(*int64)(unsafe.Add(a, uint32(C+T))) = 4785070309113856
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bp + 1
	goto c
i:
	K = J
	goto B
A:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = *(*float64)(unsafe.Add(a, _consts[86]))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+base.I32_trunc_sat_f64_u(cH)+c)+4)))
	J = ba
	goto i
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = b + 208
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = 0
	bs = m.G0
	l = bs - 16
	m.G0 = l
	bt = *(*int32)(unsafe.Add(a, _consts[88]))
	V = (bt + F) << 3
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	if V <= G {
		goto ak
	}
	if G != 0 {
		goto al
	}
	v = float64(4096)
am:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto v
	}
	W = base.I32_trunc_sat_f64_s(v)
an:
	n = W
ao:
	if n < V {
		n = n << 1
		goto ao
	}
	Fn8829(m, l, n)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l)))
	aI = *(*float64)(unsafe.Add(a, _consts[90]))
	if base.F64_eq(aI, float64(0)) != 0 {
		goto w
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[88]))
	X = bw << 3
	if X == bv {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, Y+base.I32_trunc_sat_f64_u(aH), Y+base.I32_trunc_sat_f64_u(aI), X)
w:
	*(*int64)(unsafe.Add(a, _consts[91])) = c0
	bx = 0
	*(*float64)(unsafe.Add(a, _consts[90])) = aH
	*(*int32)(unsafe.Add(a, _consts[89])) = n
ak:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(U))) = aQ
	m.G0 = l + 16
	Z = F << 3
	if Z == 0 {
		goto ap
	}
	by = 0
	cK = *(*float64)(unsafe.Add(a, _consts[90]))
	aa = C + base.I32_trunc_sat_f64_u(cK)
	bz = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = 3
	base.MemoryCopy(m, aa+bz<<(uint(ab)%32), aa+bq<<(uint(ab)%32), Z)
ap:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bB + F
	goto c
a:
	return 0
t:
	bi = Fn10005(m, u)
	a = m.M
	O = bi
	goto ag
ae:
	u = base.F64_convert_i32_s(E)
	goto af
ai:
	T = R
	goto aj
v:
	bu = Fn10005(m, v)
	a = m.M
	W = bu
	goto an
al:
	v = base.F64_convert_i32_s(G)
	goto am
k:
	f = ac
	goto H
G:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	cN = *(*float64)(unsafe.Add(a, _consts[86]))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(cN)+o)+4)))
	ac = bI
	goto k
l:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	a1 = 4680674875512193024
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn9243(m, b, b+112)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ae = ad
	goto J
I:
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*float64)(unsafe.Add(a, _consts[86]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+base.I32_trunc_sat_f64_u(cQ)+p)+4)))
	ad = bP
	goto m
g:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = 4680677624291262464
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	Fn9243(m, b, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto g
ab:
	cr = 0
	cs = Fn10106(m, cr, 4)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[83]))
	ct = *(*int32)(unsafe.Add(a, _consts[84]))
	if aE < ct {
		ag = aE
		x = cs
		goto K
	}
	goto aq
n:
	y = ah
	goto N
M:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = *(*float64)(unsafe.Add(a, _consts[86]))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+base.I32_trunc_sat_f64_u(cT)+r)+4)))
	ah = bZ
	goto n
O:
	cn = Fn9272(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(cn)
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
	Fn10120(m, b+208, x, b+96)
	a = m.M
	cp = 0
	aD = *(*int32)(unsafe.Add(a, _consts[83]))
	cq = *(*int32)(unsafe.Add(a, _consts[84]))
	if aD < cq {
		r = aD
		goto L
	}
	goto g
P:
	ch = 0
	aS = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	ci = 8
	aT = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	cX = *(*float64)(unsafe.Add(a, _consts[82]))
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[81])))
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aA = Fn10151(m, b+80, b+64)
	a = m.M
	if aA != 2 {
		aC = aA
		goto ar
	}
	if aU == 2 {
		goto x
	}
	if aU&4294967167 != 67 {
		goto x
	}
	aB = base.I32_trunc_sat_f64_u(cX)
	if aB == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q+aB)))
	aC = base.B2i32(cj == 0)
ar:
	if aC != 0 {
		goto y
	}
x:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	Fn8929(m, b+128, b+48, b+32)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(cY, float64(0)) != 0 {
		goto s
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aJ
	aM = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_ne(aM, float64(0)) != 0 {
		aO = aM
		goto as
	}
	cl = 0
	cm = Fn10106(m, cl, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[81])) = 72
	aN = base.F64_convert_i32_u(cm)
	*(*float64)(unsafe.Add(a, _consts[82])) = aN
	aO = aN
as:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	Fn10120(m, b+208, base.I32_trunc_sat_f64_u(aO), b+16)
	a = m.M
	goto s
Q:
	if h&4398046511104 != 0 {
		aj = b + 208
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		cU = *(*float64)(unsafe.Add(a, uint32(b)+208))
		e = cU
		goto h
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
R:
	if i&4398046511104 != 0 {
		ak = b + 208
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		cV = *(*float64)(unsafe.Add(a, uint32(b)+208))
		d = cV
		goto b
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto b
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto at
	}
	al = 2147483647
au:
	if base.F64_ne(e, e) != 0 {
		goto av
	}
	am = al
aw:
	an = am
	goto S
at:
	al = -2147483648
	goto au
av:
	am = 0
	goto aw
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ax
	}
	ao = 2147483647
ay:
	if base.F64_ne(d, d) != 0 {
		goto az
	}
	ap = ao
aA:
	aq = ap
	goto T
ax:
	ao = -2147483648
	goto ay
az:
	ap = 0
	goto aA
q:
	b9 = Fn10005(m, w)
	a = m.M
	at = b9
	goto X
V:
	w = base.F64_convert_i32_s(H)
	goto W
Z:
	ay = aw
	goto aa
F:
	switch f + -115 {
	case 0, 4:
		goto e
	case 1, 2, 3:
		goto f
	default:
	}
	if f == 100 {
		goto e
	}
	goto f
	goto f
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, d, Q, j, s, e, t, R, S, u, v, T, U, l, w, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, x, ag, ah, h, ai, aj int64
	var y, ak, al, am, an, z, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var A, ay, az, n, B, C, aA, aB int64
	var aC, b, i, g, aD, aE, aF, D, aG, aH, aI, E, aJ, aK, aL, aM int32
	var aN, aO, k, c, aP, aQ, o, aR, F, aS, aT, aU, G, H, aV, aW int32
	var aX, aY, aZ int32
	var a0, a1, p, I, J, K, q, L, N, a2, r, O, a3, a4, P, a5 float64
	f = 0
	aC = m.G0
	b = aC - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = i + base.I32_trunc_sat_f64_u(a0)
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aD) < 2 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(aE) < 2 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+aF)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
p:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aH != 0 {
		goto q
	}
r:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
c:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	u = 4679264202093756416
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn9224(m, b+384, b+240, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = *(*int64)(unsafe.Add(a, uint32(b)+392))
	w = l & 4294967295
	if w != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(I) != 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9327(m, l0, b+16, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return
s:
	Fn10017(m, 42, 69992)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 5120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = base.I32_trunc_sat_f64_u(q)
	h = *(*int64)(unsafe.Add(a, uint32(b)+328))
	c = base.I32_wrap_i64(h)
	if c&-129 == 67 {
		goto e
	}
	if c < 6 {
		goto e
	}
	if base.B2i32(c == 7)&base.B2i32(k == 0) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = q
	if c == 7 {
		F = k
		goto i
	}
	if c != 33 {
		goto t
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	Fn8776(m, b+384, b+128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(y+-1) {
		goto u
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+384))
	N = float64(0)
	o = base.F64_gt(L, N) | base.F64_lt(L, N) ^ 1
j:
	r = base.F64_convert_i32_u(o)
v:
	O = float64(0)
	if base.F64_gt(r, O)|base.F64_lt(r, O) != 1 {
		goto k
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
w:
	if h != 7 {
		goto x
	}
	if k == 0 {
		goto g
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = q
	if c == 7 {
		G = k
		goto l
	}
	if c != 33 {
		goto y
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = au
	Fn9297(m, b+352, b+80)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+360))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	n = av
	P = a3
z:
	if base.I32_wrap_i64(n) == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = P
A:
	B = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn8764(m, b+384, b+48, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_eq(a5, float64(0)) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
B:
	Fn10017(m, 42, 69920)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn10017(m, 42, 25856)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aI)))
	if e != 0 {
		goto C
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	goto c
o:
	if d&4398046511104 == 0 {
		goto D
	}
	D = b + 384
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = Q
	p = a1
E:
	if j == 0 {
		goto b
	}
	if j != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto b
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = p
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		goto r
	}
	goto p
D:
	j = int64(uint64(d)>>43) & 255
	p = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto E
C:
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		E = b + 384
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
f:
	if w != 6 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	Fn9876(m, b+304, b+208, b+192, b+176, b+160)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(x+-1) {
		goto G
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+304))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto h
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
G:
	if x == 0 {
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	aM = Fn10003(m, b+144)
	a = m.M
	if aM != 0 {
		goto h
	}
	goto n
e:
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	if h == 0 {
		goto g
	}
	goto w
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
i:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i+F)+4)))
	r = base.F64_convert_i32_u(aS & 1)
	goto v
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	Fn9295(m, b+368, b+96)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	ao = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	if base.I32_wrap_i64(z) != 7 {
		goto k
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	F = base.I32_trunc_sat_f64_u(a2)
	goto i
u:
	if base.B2i32(y == 0) != 0 {
		o = 1
		goto j
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	aQ = Fn10003(m, b+112)
	a = m.M
	o = base.B2i32(aQ == 0)
	goto j
m:
	Fn9435(m, b+256, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto A
l:
	H = i + G
	az = int64(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	aV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	n = az
	P = base.F64_convert_i32_s(aV)
	goto z
y:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	Fn9295(m, b+384, b+64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	ay = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	if base.I32_wrap_i64(A) != 7 {
		goto m
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	G = base.I32_trunc_sat_f64_u(a4)
	goto l
}
func Fn9782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, b, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, D, aK, aL int32
	var aM, p, aN, aO, aP, aQ, E, aR, F, h, q, G, H, I, i, J int32
	var K, L, N, r, j, k, O, P, s, Q, R, l, aS, aT int32
	var c, S, aU, aV, aW, aX, aY, T, aZ, U, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, t, V, W, X, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, Y, br, bs, Z, bt, bu, aa int64
	var bv, bw, ab, ac, ad, bx, by, bz, bA, f, u, e, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, v, w, x, y, ap, aq, z, A, n int64
	var B, ar, C, as, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, at, bK, au, bL, bM, bN, bO, d, o, av, aw, g, ax, bP, bQ float64
	ay = m.G0
	b = ay - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+576)) < 131073 {
		goto e
	}
	Fn8678(m, b+576)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU != S {
		goto q
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(bJ, float64(0)) == 0 {
		goto f
	}
r:
	at = float64(1.11052e+06)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = at
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 0
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = U
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 != U {
		goto t
	}
	bK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(bK, float64(0)) != 0 {
		goto g
	}
h:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	V = t & 4294967295
	if V != 4 {
		goto u
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	X = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	Fn9070(m, b+2624, 3, b+240, b+224)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
v:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	Fn9075(m, b+512, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	Fn9781(m, b+496, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bl != 1 {
		goto i
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bm != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	bM = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bN = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_add(bM, bN)
c:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
w:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	ab = 4697488332446236672
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn9233(m, b+448, b+112, b+96)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if V != 4 {
		goto x
	}
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	ad = 4633641066610819072
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9070(m, b+432, 4, b+64, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
y:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	Fn9781(m, b+416, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if bD != 1 {
		goto j
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if bE != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bP = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(bP, bQ)
k:
	m.G0 = b + 2640
	return
a:
	return
f:
	at = float64(6352)
	goto s
q:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aB = Fn10149(m, b+336, b+320)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		goto r
	}
	goto f
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	Fn9067(m, b+544, b+272)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aG != 4 {
		goto z
	}
	Fn9010(m, b+528, 1, float64(0), au)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a8
	goto h
t:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	aD = Fn10149(m, b+304, b+288)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto h
	}
	goto g
z:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_neg(au)
	goto A
u:
	if t == 1 {
		D = l1
		goto B
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	Fn9067(m, b+2624, b+256)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = b + 2624
B:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_div(bL, float64(60))
	goto v
i:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn9558(m, b+480, b+176, b+160)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if p < 6 {
		goto c
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bO) == 0) != 0 {
		goto c
	}
	if p|128 == 195 {
		goto c
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	Z = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn9293(m, b+464, b+144, b+128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto w
x:
	if t == 1 {
		E = l1
		goto C
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	Fn9067(m, b+2624, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	E = b + 2624
C:
	d = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_gt(d, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(d, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(d, base.F64_trunc(d)) != 0 {
		goto d
	}
	aR = base.I32_rem_s(base.I32_trunc_sat_f64_s(d), int32(60))
	ax = base.F64_convert_i32_s(aR)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ax
	goto y
d:
	o = float64(60)
	f = base.I64_reinterpret_f64(o)
	u = f << 1
	if u == 0 {
		goto l
	}
	if base.F64_ne(o, o) != 0 {
		goto l
	}
	e = base.I64_reinterpret_f64(d)
	F = 2047
	h = base.I32_wrap_i64(int64(uint64(e)>>52)) & F
	if h != F {
		goto E
	}
l:
	av = base.F64_mul(d, o)
	g = base.F64_div(av, av)
b:
	ax = g
	goto D
E:
	ae = e << 1
	if uint64(u) < uint64(ae) {
		goto F
	}
	if ae == u {
		goto G
	}
	aw = d
H:
	g = aw
	goto b
F:
	q = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if h != 0 {
		goto I
	}
	G = 0
	af = e << 12
	if af < 0 {
		i = G
		goto J
	}
	ag = af
	H = G
K:
	I = H + -1
	ah = ag << 1
	if -1 < ah {
		ag = ah
		H = I
		goto K
	}
	i = I
J:
	ai = e << (uint(base.I64_extend_i32_u(1-i)) % 64)
	if q != 0 {
		ak = ai
		J = i
		goto m
	}
	al = ai
	K = i
L:
	am = f << 12
	if 0 <= am {
		goto M
	}
	r = 0
N:
	v = f << (uint(base.I64_extend_i32_u(1-r)) % 64)
	w = al
	j = K
	k = r
O:
	if j <= k {
		z = w
		s = j
		goto n
	}
	x = w
	O = j
P:
	y = x - v
	if y <= -1 {
		ap = x
		goto o
	}
	if y != 0 {
		ap = y
		goto o
	}
	g = base.F64_mul(d, float64(0))
	goto b
G:
	aw = base.F64_mul(d, float64(0))
	goto H
m:
	v = f&4503599627370495 | 4503599627370496
	w = ak
	j = J
	k = q
	goto O
I:
	aj = e&4503599627370495 | 4503599627370496
	if q == 0 {
		al = aj
		K = h
		goto L
	}
	ak = aj
	J = h
	goto m
M:
	an = am
	L = 0
Q:
	N = L + -1
	ao = an << 1
	if -1 < ao {
		an = ao
		L = N
		goto Q
	}
	r = N
	goto N
n:
	A = z - v
	if A <= -1 {
		n = z
		goto p
	}
	if A != 0 {
		n = A
		goto p
	}
	g = base.F64_mul(d, float64(0))
	goto b
R:
	z = aq
	s = k
	goto n
o:
	aq = ap << 1
	P = O + -1
	if k < P {
		x = aq
		O = P
		goto P
	}
	goto R
p:
	if 4503599627370495 < uint64(n) {
		C = n
		l = s
		goto S
	}
	B = n
	Q = s
T:
	R = Q + -1
	ar = B << 1
	if uint64(B) < 2251799813685248 {
		B = ar
		Q = R
		goto T
	}
	C = ar
	l = R
S:
	if l <= 0 {
		goto U
	}
	as = C + -4503599627370496 | base.I64_extend_i32_u(l)<<52
V:
	g = base.F64_reinterpret_i64(as | e&int64(-9223372036854775807-1))
	goto b
U:
	as = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-l)) % 64))
	goto V
j:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI
	Fn9558(m, l0, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn9941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, B, C, o, q, D, E, f, i, F, G, p, H, I, J int32
	var K, r, s, L, N, O, g, j, t, P, u, Q, R, h, k, S int32
	var T, U, V, W, v, w, X, Y, Z, l, aa, ab, ac, n, ad, ae int32
	var c, af, ag, ah, ai, x, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, z, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6, a7, a8, a9, ba int64
	var bb int64
	var bc, bd, be float64
	_, _ = ab, ae
	A = m.G0
	b = A - 2704
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 195 {
		goto e
	}
	if o == 72 {
		goto f
	}
	if o != 67 {
		goto g
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	f = Fn10049(m, E, 72)
	a = m.M
	i = D + f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	Fn10109(m, f, q, b+208)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn10109(m, f, 1, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(f)
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn9287(m, l0, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 2704
	return
a:
	return
h:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(n))) = 33554836
	ad = *(*int32)(unsafe.Add(a, _consts[93]))
	ae = Fn9991(m, ad, 33554854, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(l))) = 33554836
	aa = *(*int32)(unsafe.Add(a, _consts[93]))
	ab = Fn9991(m, aa, 33554854, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	Fn10157(m, b+576, b+144, 1236536, 6362528)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if U == 6 {
		goto j
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	Fn9875(m, b+544, b+128, b+112, b+96, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	goto b
e:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	h = Fn10049(m, R, 72)
	a = m.M
	k = Q + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	Fn10109(m, h, u, b+496)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	Fn10109(m, h, 1, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(h)
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	Fn9232(m, l0, b+464, b+448)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p+base.I32_trunc_sat_f64_u(bc))+12))
	if H == G {
		goto k
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	Fn10157(m, b+592, b+432, 1236536, 6356912)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if J == 6 {
		goto l
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = av
	Fn9875(m, b+544, b+416, b+400, b+384, b+368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
n:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	g = Fn10049(m, O, 72)
	a = m.M
	j = p + g
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	Fn10109(m, g, t, b+272)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	Fn10109(m, g, 1, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(g)
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	Fn9289(m, b+608, b+240, b+224)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
l:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	r = base.I32_trunc_sat_f64_u(bd)
	s = *(*int32)(unsafe.Add(a, uint32(p+r)))
	if 10033 <= uint32(s) {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	L = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[94])))
	m.T0[L].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+544, base.I64_extend_i32_u(r)|8589934592, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
j:
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = base.I32_trunc_sat_f64_u(be)
	w = *(*int32)(unsafe.Add(a, uint32(W+v)))
	if 10033 <= uint32(w) {
		goto h
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	X = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[94])))
	m.T0[X].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+544, base.I64_extend_i32_u(v)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
	goto d
}
