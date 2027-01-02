package p259

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p258"
	"unsafe"
)

func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, G, H, h, c, I, J, K, L, N, O, P, k, e int32
	var Q, l, R, S, T, U, V, n, f, W, o, X, Y, Z, i, j int32
	var p, q, aa, ab, ac, ad, r, g, ae, s, af, ag, ah int32
	var d, ai, aj, t, u, v, ak, w, al, am, an, ao, x, ap, aq, ar int64
	var as, at, au, av, y, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, z, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ, aR, aS, aT, B int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, C, D, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi float64
	var bj, bk float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(F-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aj
	Fn10157(m, b+560, b+336, 3152, 5616816)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 37
	u = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(l1)
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = v
	ak = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	Fn9886(m, b+432, b+320, b+304)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(w+-1) {
		goto e
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+432))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
b:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 2640
	return
a:
	return
c:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn10157(m, b+416, b+272, 710344, 5616888)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	if base.I32_wrap_i64(x) != 72 {
		goto f
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	L = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(a6))+12))
	if L == 0 {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	Fn10157(m, b+416, b+160, 111680, 5616960)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+416))
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a7
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	k = 4
	Fn9120(m, b+464, k)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+464))
	e = h + base.I32_trunc_sat_f64_u(ba)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a8
	Q = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694544596221296640
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(O)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bb
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a9
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	if l != 0 {
		goto h
	}
	R = Fn10115(m, 757096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(R)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	aw = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	Fn9394(m, b+416, b+144, 2502888, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	az = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn9870(m, b+528, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
e:
	if w == 0 {
		goto c
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	J = Fn10003(m, b+288)
	a = m.M
	if J != 0 {
		goto b
	}
	goto c
f:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	Fn10157(m, b+416, b+256, 111680, 6308952)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	bg = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bi = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	r = 4
	Fn9120(m, b+448, r)
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+448))
	g = h + base.I32_trunc_sat_f64_u(bk)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aT)
	ae = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bj
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = bh
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	if s != 0 {
		goto j
	}
	af = Fn10115(m, 908840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(af)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	Fn9394(m, b+416, b+240, 5617032, b+224)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a2
	Fn9870(m, b+544, b+208, b+192, b+176)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	bc = *(*float64)(unsafe.Add(a, uint32(c)+40))
	bd = *(*float64)(unsafe.Add(a, uint32(c)+24))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n = 4
	Fn9120(m, b+480, n)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+480))
	f = h + base.I32_trunc_sat_f64_u(be)
	aH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aH)
	W = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694544596221296640
	bf = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bf
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bc
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	if o != 0 {
		goto l
	}
	X = Fn10115(m, 757144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(X)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	aI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn9394(m, b+416, b+64, 2502960, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	i = Fn10049(m, Z, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	p = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	Fn10109(m, i, q, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(i)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	aN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	Fn9301(m, b+528, b+p, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
h:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	goto i
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto m
j:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto k
}
func Fn191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, d, j, K, L, N, O, P, Q, R, k, l, e int32
	var n, S, T, U, V, W, X, Y, Z, o, p, f, q, aa, ab, r int32
	var g, s, ac, ad, h, ae, t, af, ag, ah int32
	var c, u, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw, v, w, ax, ay, x, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, y, z, aN, aO, A, aP, aQ, aR, aS, B, aT, aU int64
	var aV, aW, C, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, D, E, bc, bd, be, F, G, bf, bg, bh float64
	H = m.G0
	b = H - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+768)) < 131073 {
		goto b
	}
	Fn8678(m, b+768)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = d + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(j)+1632)))
	a8 = *(*float64)(unsafe.Add(a, uint32(j)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	Fn10157(m, b+736, b+400, 315992, 5468784)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ao
	Fn10157(m, b+688, b+384, 128016, 5468856)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn10157(m, b+672, b+368, 222232, 5468928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	Fn10157(m, b+672, b+352, 128016, 5469000)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	Fn10157(m, b+656, b+336, 222240, 5469072)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if aw != 1 {
		goto c
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+656))
	k = 1
	D = base.F64_add(ba, float64(1))
d:
	l = 2
	Fn9120(m, b+640, l)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(b)+640))
	e = d + base.I32_trunc_sat_f64_u(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a9
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if n != 0 {
		goto e
	}
	S = Fn10115(m, 720576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(S)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aB
	Fn9394(m, b+528, b+288, 2474952, b+272)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	Fn10157(m, b+624, b+256, 128040, 5469144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	Fn10157(m, b+528, b+240, 222232, 5469216)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	Fn10157(m, b+608, b+224, 128040, 5469288)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aL
	Fn10157(m, b+592, b+208, 222240, 5469360)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if aM != 1 {
		goto g
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+592))
	o = 1
	F = base.F64_add(bd, float64(1))
h:
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	G = *(*float64)(unsafe.Add(a, uint32(b)+576))
	f = d + base.I32_trunc_sat_f64_u(G)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = F
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if q != 0 {
		goto i
	}
	aa = Fn10115(m, 720608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(aa)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	aP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn9394(m, b+528, b+160, 2475024, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	r = 2
	Fn9120(m, b+560, r)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = d + base.I32_trunc_sat_f64_u(bf)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = E
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if s != 0 {
		goto k
	}
	ac = Fn10115(m, 720640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(ac)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aV
	Fn9394(m, b+528, b+128, 2475096, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	bg = *(*float64)(unsafe.Add(a, uint32(l4)))
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 2)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+544))
	h = d + base.I32_trunc_sat_f64_u(bh)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aW)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bg
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ae)
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if t != 0 {
		goto m
	}
	af = Fn10115(m, 720672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(af)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	aX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	Fn9394(m, b+528, b+96, 2475168, b+80)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
n:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = b + 2816
		return
	}
a:
	return
c:
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = w
	ax = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	Fn9558(m, b+528, b+320, b+304)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	k = R
	D = bb
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(n)
	goto f
g:
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	aN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	Fn9558(m, b+528, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	be = *(*float64)(unsafe.Add(a, uint32(b)+528))
	o = Z
	F = be
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(q)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(t)
	goto n
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, O, P, v, d, f, Q, g, r, R, w, x, y, S, z int32
	var e, T, s, t, h, U, i, u, V, A, B, C, W, X, Y, Z int32
	var aa, ab, ac, ad, j, k, D, E, ae, af, ag, ah int32
	var c, ai, aj, ak, al, l, am, n, F, G, an, ao, H, ap, aq, ar int64
	var as, at, au, I, J, o, av, aw, ax, ay, p, K, az, aA, aB, aC int64
	var aD, q, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var L, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd float64
	N = m.G0
	b = N - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(O-(b+752)) < 131073 {
		goto c
	}
	Fn8678(m, b+752)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ai == 7 {
		goto g
	}
	f = v
h:
	if f == 0 {
		g = v
		goto i
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = Q
i:
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[10])))
	if int32(uint32(r)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	w = d + R
	x = r & 65535
	y = x << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	a6 = *(*float64)(unsafe.Add(a, uint32(w+y+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = a6
j:
	l = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	am = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	if l == 0 {
		goto e
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	z = base.I32_trunc_sat_f64_u(a7)
	if l != 7 {
		goto k
	}
	if z == 0 {
		goto e
	}
k:
	e = d + l1
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a8
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	F = 4681372515640016896
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	a9 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a9
	ba = *(*float64)(unsafe.Add(a, uint32(e)+56))
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	Fn9870(m, b+672, b+400, b+384, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	bb = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bb
	bc = *(*float64)(unsafe.Add(a, uint32(l2)))
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ar == 7 {
		goto l
	}
	h = s
m:
	if h == 0 {
		i = s
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = U
n:
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[11])))
	if int32(uint32(u)>>16) != i {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	A = d + V
	B = u & 65535
	C = B << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	bd = *(*float64)(unsafe.Add(a, uint32(A+C+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bd
o:
	I = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = J
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	av = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn9870(m, b+496, b+336, b+320, b+304)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ay
	Fn10112(m, t, 0, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+t))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(t)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	aB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	Fn9876(m, b+608, b+272, b+256, b+240, b+224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	aE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	Fn9870(m, b+592, b+208, b+192, b+176)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.I32_wrap_i64(l) != 72 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	if aa == 0 {
		goto q
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	Fn10157(m, b+576, b+96, 111680, 4242624)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	Fn9870(m, b+544, b+80, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 2800
	return
a:
	return
g:
	f = base.I32_trunc_sat_f64_u(a5)
	goto h
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	Fn9162(m, b+544, b+416, 469752, 4242480)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = base.I32_trunc_sat_f64_u(bc)
	goto m
f:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	Fn9162(m, b+544, b+352, 469784, 4242552)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto o
p:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	Fn10157(m, b+560, b+160, 111680, 6241488)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	Fn9870(m, b+544, b+144, b+128, b+112)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	j = Fn10049(m, ad, 72)
	a = m.M
	k = d + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	D = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	Fn10109(m, j, E, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(j)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	aS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	Fn9301(m, b+544, b+D, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, r, g, h, s, j, S, T, U, V, W, X, k int32
	var Y, t, Z, aa, ab, ac, ad, ae, u, v, n, o, w, af, p, l int32
	var q, i, ag, ah, ai, x, y, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, z, aA int32
	var c, aB, aC, A, aD, aE, aF, aG, f, B, C, aH, aI, aJ, aK, aL int64
	var aM, D, aN, aO, E, aP, aQ, aR, F, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, G, bo, bp, bq, br, bs, bt int64
	var bu, bv int64
	var bw, bx, d, H, I, J, K, L, N, e, O float64
	_, _ = U, ab
	P = m.G0
	b = P - 2608
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Q-(b+560)) < 131073 {
		goto g
	}
	Fn8678(m, b+560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aC
	r = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(b)+552)))
	if A != 7 {
		k = r
		goto d
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+544))
	h = base.I32_trunc_sat_f64_u(bw)
	s = g + h
	j = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if j == 0 {
		k = h
		goto d
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	S = Fn9094(m, b+368)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		k = h
		goto d
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V+W+j*24)+22)))
	if X == 0 {
		goto j
	}
	k = h
d:
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aG
	Fn8826(m, b+416, b+352)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+416))
	t = base.I32_trunc_sat_f64_u(bx)
	Z = *(*int32)(unsafe.Add(a, uint32(g+t)))
	u = r
	v = k
	n = Z
	o = 65536
	w = t
k:
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	if n != 0 {
		goto l
	}
	O = float64(0)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aA == 0 {
		goto n
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	Fn10004(m, l0, b+16, b)
	a = m.M
o:
	m.G0 = b + 2608
	return
a:
	return
j:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad+j*24)+8))
	u = ae + 8
	v = h
	n = aa
	o = j
	w = 0
	goto k
l:
	p = g + w
	l = 0
	q = g
	i = u + g + 4
	d = float64(0)
p:
	if o != 65536 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ag) <= uint32(l) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ah) <= uint32(l) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+ai)))
	if f == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(f) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
s:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(g+v)+6)))
	if o == al {
		goto c
	}
	if A != 7 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	if am == af {
		goto c
	}
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aM
	Fn9434(m, b+400, b+336, b+320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(D+-1) {
		goto u
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+400))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto c
	}
	e = d
b:
	z = l + 1
	if n != z {
		l = z
		q = q + 8
		i = i + 12
		d = e
		goto p
	}
	O = e
	goto m
e:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	goto f
q:
	y = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i+y))))
	if aj&y == 0 {
		e = d
		goto b
	}
	B = int64(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if B == 5 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ak)
	goto s
r:
	if f&4398046511104 != 0 {
		x = b + 416
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto f
c:
	ap = Fn9364(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ap)
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aP
	Fn10157(m, b+496, b+288, 96544, 2489208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if as != 6 {
		goto v
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	Fn8778(m, b+384, b+192)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(F+-1) {
		goto w
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+384))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto h
	}
i:
	be = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	Fn9870(m, b+416, b+80, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
x:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
y:
	G = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(G+-1) {
		goto z
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+480))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		e = d
		goto b
	}
A:
	e = base.F64_add(d, float64(1))
	goto b
u:
	if D == 0 {
		e = d
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	ao = Fn10003(m, b+304)
	a = m.M
	if ao == 0 {
		e = d
		goto b
	}
	goto c
v:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	Fn10157(m, b+432, b+272, 96720, 6293328)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	Fn9876(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
h:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	Fn10157(m, b+448, b+160, 96720, 5513712)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	Fn9876(m, b+464, b+144, b+128, b+112, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
w:
	if F == 0 {
		goto i
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aT
	at = Fn10003(m, b+176)
	a = m.M
	if at == 0 {
		goto i
	}
	goto h
z:
	if G == 0 {
		e = d
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	az = Fn10003(m, b+32)
	a = m.M
	if az == 0 {
		e = d
		goto b
	}
	goto A
n:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto o
}
func Fn751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, v, c, g, al, h, p, am, w, x, y, an, ao int32
	var z, i, ap, j, q, aq, A, B, C, ar, D, as, E, k, at, l int32
	var r, au, F, G, H, av, I, aw, ax, J, n, ay, o, s, az, K int32
	var L, N, aA, aB, O, e, aC, P, aD, aE, Q, f, R, aF, aG int32
	var d, aH, aI, aJ, aK, S, T, aL, aM, aN, aO, aP, aQ, t, U, V int64
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, u, W, X, a1, a2, a3 int64
	var Y, a4, a5, a6, a7, a8, a9, Z, aa, ba, bb, bc, ab, bd, be, bf int64
	var bg, ac, bh, bi, bj, ad, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, ae, af, bu, bv, bw, ag, ah, bx, by float64
	ai = m.G0
	b = ai - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aj-(b+448)) < 131073 {
		goto b
	}
	Fn8678(m, b+448)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto i
	}
	g = v
j:
	if g == 0 {
		h = v
		goto k
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = al
k:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(p)>>16) != h {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	w = c + am
	x = p & 65535
	y = x << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aI
	bo = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bo
l:
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn10157(m, b+368, b+256, 262944, 3235416)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto m
	}
	i = z
n:
	if i == 0 {
		j = z
		goto o
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ap
o:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bq = *(*float64)(unsafe.Add(a, uint32(b)+368))
	if j == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(q)>>16) != j {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	A = c + aq
	B = q & 65535
	C = B << 3
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	D = A + C + q&65528 + 8
	t = aN
p:
	br = *(*float64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = br
	U = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	V = 2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	aR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	Fn9870(m, b+416, b+224, b+208, b+192)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	E = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aW == 7 {
		goto q
	}
	k = E
r:
	if k == 0 {
		l = E
		goto s
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = at
s:
	if l == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(r)>>16) != l {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + au
	G = r & 65535
	H = G << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	I = F + H + r&65528 + 8
	u = aX
t:
	bt = *(*float64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = bt
	W = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn9870(m, b+336, b+160, b+144, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(Y+-1) {
		goto u
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+336))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto f
	}
g:
	O = 2
	Fn9120(m, b+384, O)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = c + base.I32_trunc_sat_f64_u(ag)
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4688588473014157312
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if P != 0 {
		goto v
	}
	aD = Fn10115(m, 282016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(aD)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	bd = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	Fn9394(m, b+368, b+48, 2217048, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
w:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+392))
	ac = bg
	ah = ag
x:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bi
	Q = 2
	Fn9120(m, l0, Q)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = c + base.I32_trunc_sat_f64_u(bx)
	bj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ac)
	by = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = by
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ah
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if R != 0 {
		goto y
	}
	aF = Fn10115(m, 282048)
	a = m.M
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(aF)
	bk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9394(m, b+368, b+16, 2217120, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
z:
	m.G0 = b + 2496
	return
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(bn)
	goto j
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	Fn9162(m, b+368, b+272, 245536, 3235344)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto l
m:
	i = base.I32_trunc_sat_f64_u(bp)
	goto n
d:
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	Fn9162(m, b+368, b+240, 269720, 3235488)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	D = b + 368
	t = aQ
	goto p
q:
	k = base.I32_trunc_sat_f64_u(bs)
	goto r
e:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9162(m, b+368, b+176, 264544, 3235560)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	I = b + 368
	u = a0
	goto t
f:
	J = 0
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto A
	}
	n = J
B:
	if n == 0 {
		o = J
		goto C
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ay
C:
	if o == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[19])))
	if int32(uint32(s)>>16) != o {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	K = c + az
	L = s & 65535
	N = L << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	bv = *(*float64)(unsafe.Add(a, uint32(K+N+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = bv
D:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	Fn9881(m, b+368, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ac = bc
	ah = bw
	goto x
u:
	if Y == 0 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a5
	ax = Fn10003(m, b+112)
	a = m.M
	if ax == 0 {
		goto g
	}
	goto f
A:
	n = base.I32_trunc_sat_f64_u(bu)
	goto B
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Fn9162(m, b+368, b+96, 281696, 3235632)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(P)
	goto w
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(R)
	goto z
}
func Fn1103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, af, ag, ah, ai, aj, w, d, f, ak, g, o, al, x, y int32
	var z, am, an, ao, c, A, h, ap, i, p, aq, B, C, D, ar, as int32
	var at, E, j, au, k, q, av, F, G, H, aw, ax, ay, az, I, l int32
	var aA, n, r, aB, J, K, L, aC, aD, aE int32
	var e, N, O, aF, aG, P, aH, aI, aJ, aK, aL, aM, aN, aO, s, t int64
	var Q, R, aP, aQ, S, aR, aS, aT, aU, aV, aW, T, U, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, V, W, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, u, v, X, Y, bh, bi, bj, bk, Z int64
	var aa, ab, bl, bm, ac, ad, bn, bo, bp, bq, br, bs float64
	ae = m.G0
	b = ae - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(af-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	N = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	Fn9906(m, b+432, b+336, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(P+-1) {
		goto l
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto d
	}
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aL == 7 {
		goto m
	}
	f = w
n:
	if f == 0 {
		g = w
		goto o
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = ak
o:
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(o)>>16) != g {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + al
	y = o & 65535
	z = y << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	bm = *(*float64)(unsafe.Add(a, uint32(x+z+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bm
p:
	s = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	Q = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	Fn9870(m, b+384, b+272, b+256, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(S+-1) {
		goto q
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		c = d
		goto b
	}
g:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
r:
	m.G0 = b + 2560
	return
a:
	return
b:
	A = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT == 7 {
		goto s
	}
	h = A
t:
	if h == 0 {
		i = A
		goto u
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ap
u:
	if i == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(p)>>16) != i {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + aq
	C = p & 65535
	D = C << 3
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	bo = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bo
v:
	T = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	Fn9881(m, b+448, b+192, b+176)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn9907(m, b+400, b+160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	E = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 7 {
		goto w
	}
	j = E
x:
	if j == 0 {
		k = E
		goto y
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = au
y:
	if k == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[22])))
	if int32(uint32(q)>>16) != k {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + av
	G = q & 65535
	H = G << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a4
	bq = *(*float64)(unsafe.Add(a, uint32(F+H+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bq
z:
	V = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	Fn9881(m, b+464, b+128, b+112)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ay == 0 {
		goto A
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	Fn9166(m, b+400, b+96, 127912, b+80, 3139512, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	I = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto B
	}
	l = I
C:
	if l == 0 {
		n = I
		goto D
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aA
D:
	if n == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[23])))
	if int32(uint32(r)>>16) != n {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	J = c + aB
	K = r & 65535
	L = K << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bs = *(*float64)(unsafe.Add(a, uint32(J+L+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bs
k:
	u = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = v
	X = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto r
d:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aj
	goto b
l:
	if P == 0 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	ai = Fn10003(m, b+304)
	a = m.M
	if ai == 0 {
		goto e
	}
	goto d
m:
	f = base.I32_trunc_sat_f64_u(bl)
	goto n
f:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aO
	Fn9162(m, b+400, b+288, 267832, 3139296)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto p
q:
	if S == 0 {
		goto g
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aS
	ao = Fn10003(m, b+224)
	a = m.M
	if ao == 0 {
		goto g
	}
	c = d
	goto b
s:
	h = base.I32_trunc_sat_f64_u(bn)
	goto t
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	Fn9162(m, b+400, b+208, 244960, 3139368)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
w:
	j = base.I32_trunc_sat_f64_u(bp)
	goto x
i:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn9162(m, b+400, b+144, 277048, 3139440)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto z
A:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	l = base.I32_trunc_sat_f64_u(br)
	goto C
j:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	Fn9162(m, b+400, b+64, 245008, 3139584)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, j, O, s, P, Q, R, S, A, B, aB int32
	var C, f, T, aC, aD, U, aE, D, V, t, aF, E, aG, n, W, g int32
	var aH, aI, aJ, X, aK, aL, F, o, u, Y, aM, Z, v, aN, aO, aa int32
	var w, ab, G, aP, aQ, p, ac, ad, aR, aS, aT, ae, af, ag, ah, ai int32
	var aU, aj, ak, aV, aW, al, aX int32
	var x, aY, aZ, am, e, a0, H, an, a1, a2, q, ao, y, a3, a4, a5 int64
	var a6, I, a7, a8, a9, ba, bb, h, bc, J, ap, bd, be, bf, bg, bh int64
	var bi, k, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, aq int64
	var bL, bM, bN, bO, ar, bP, r, as, z, K, bQ, d, bR, at, L, bS float64
	var c, l, bT, i, bU, au, N, av float64
	aw = m.G0
	b = aw - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+416)) < 131073 {
		goto h
	}
	Fn8678(m, b+416)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn9551(m, b+368, b+320)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	O = base.I32_trunc_sat_f64_u(bL)
	s = j + O
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P < 1 {
		goto i
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(bM)
	R = j + Q
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = base.I32_trunc_sat_f64_u(bN)
	A = j + S
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = base.B2i32(B == 72)
	C = base.I32_wrap_i64(am)
	f = aA
	T = P
p:
	if uint32(T) <= uint32(f) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aC) <= uint32(f) {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aD+f<<3)))
	if e == 0 {
		goto d
	}
	if uint64(e) < 18444492273895866368 {
		goto q
	}
	if e&4398046511104 == 0 {
		goto r
	}
	U = b + 368
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+368))
	H = a0
	ar = bO
s:
	if base.I32_wrap_i64(H) != 0 {
		q = H
		r = ar
		goto t
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(O)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = an
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	Fn9424(m, b+368, b+304, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+368))
	q = a2
	r = bP
t:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	D = f + 1
	if aB == 0 {
		t = D
		y = q
		z = r
		goto j
	}
	if q != 1 {
		E = D
		I = q
		K = r
		goto e
	}
	n = D
	d = r
u:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(g) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aH) <= uint32(g) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aI) <= uint32(g) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aJ+g<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto w
	}
	o = n
	u = 1
	k = 1
	c = d
	l = base.F64_reinterpret_i64(h)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	Y = base.I32_wrap_i64(k)
	if Y != 0 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto b
	}
x:
	if u == 0 {
		goto y
	}
	if C == 72 {
		goto z
	}
	if C == 81 {
		goto A
	}
	if C != 0 {
		goto B
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	m.G0 = b + 2464
	return
g:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+368))
	o = F
	u = 1
	k = bi
	c = L
	l = bS
	goto f
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn9878(m, b+368, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	o = E
	u = base.B2i32(base.I32_wrap_i64(I) == 1)
	k = bb
	c = K
	l = bQ
	goto f
j:
	if B&-129 != 67 {
		E = t
		I = y
		K = z
		goto e
	}
	if y != 1 {
		E = t
		I = y
		K = z
		goto e
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	Fn9060(m, b+368, b+288, b+272)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	F = t
	L = z
	goto g
q:
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	V = f + 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	as = base.F64_reinterpret_i64(e)
	if B == 72 {
		n = V
		d = as
		goto u
	}
	t = V
	y = ao
	z = as
	goto j
r:
	H = int64(uint64(e)>>43) & 255
	ar = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto s
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	W = 0
E:
	g = W
	goto v
D:
	W = -1
	goto E
l:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	Fn9878(m, b+368, b+224, b+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = n
	L = d
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(S)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	bd = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	Fn9424(m, b+368, b+192, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	F = n
	L = d
	goto g
w:
	if h&4398046511104 == 0 {
		goto F
	}
	X = b + 368
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+368))
	J = bc
	at = bR
G:
	if base.I32_wrap_i64(J) != 0 {
		o = n
		u = 1
		k = J
		c = d
		l = at
		goto f
	}
	goto c
F:
	J = int64(uint64(h)>>43) & 255
	at = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto G
b:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if o < al {
		f = o
		T = al
		goto p
	}
	goto i
y:
	if am&4294967295 == 0 {
		goto C
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	Fn9292(m, b+368, b+176, b+160, b+144)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
B:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9292(m, b+368, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
A:
	if k == 1 {
		i = l
		goto H
	}
	if Y != 1 {
		goto I
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bs
J:
	bT = *(*float64)(unsafe.Add(a, uint32(b)+368))
	i = bT
H:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	w = base.I32_trunc_sat_f64_u(c)
K:
	if base.F64_ne(c, base.F64_convert_i32_u(w)) != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if ab != -1 {
		ai = ab
		goto L
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	G = b + 112
	aP = 0
	aQ = m.G0
	p = aQ - 16
	m.G0 = p
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*float64)(unsafe.Add(a, uint32(G)))
	ad = ac + base.I32_trunc_sat_f64_u(bU)
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aR-aS+ac)))
	if aT&2147483647 == 2147483646 {
		ah = aP
		goto M
	}
	bx = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(p))) = by
	ae = Fn9061(m, p)
	a = m.M
	af = 0
	if af < ae {
		goto N
	}
	ag = af
O:
	ah = ag
M:
	m.G0 = p + 16
	ai = ah
L:
	if uint32(ai) <= uint32(w) {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Q:
	*(*uint8)(unsafe.Add(a, uint32(j+aU+w)+4)) = uint8(ak)
	goto b
z:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_u(c)
R:
	if 2147483646 < uint32(v) {
		goto o
	}
	if base.F64_ne(c, base.F64_convert_i32_u(v)) != 0 {
		goto o
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	Fn10112(m, Q, v, b+48)
	a = m.M
	goto b
n:
	if base.F64_gt(c, float64(0)) != 0 {
		goto S
	}
	Z = 0
T:
	v = Z
	goto R
S:
	Z = -1
	goto T
o:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn9292(m, b+368, b+96, b+80, b+64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
I:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	Fn9062(m, b+368, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto J
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	aa = 0
V:
	w = aa
	goto K
U:
	aa = -1
	goto V
N:
	ag = ae
	goto O
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aj = 0
		goto W
	}
	au = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), au)), i)
	if base.F64_lt(N, float64(0)) != 0 {
		goto X
	}
	av = N
Y:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(av))
W:
	ak = aj
	goto Q
X:
	av = base.F64_add(N, au)
	goto Y
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, N, f, g, d, O, o, P, Q, R, p, q, r, S int32
	var T, U, s, t, V, W, X, Y, Z, aa, u, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al int32
	var c, h, v, w, am, x, y, an, ao, ap, aq, ar, as, at, au, z int64
	var A, av, aw, ax, ay, az, aA, B, C, aB, aC, e, D, i, E, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, aR, j int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, F, a4, a5, a6 int64
	var a7, G int64
	var H, a8, a9, ba, bb, l, n, I, J, bc, bd float64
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 2)
	a = m.M
	d = f + g
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = H
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(h)
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto h
	}
	Fn10056(m, g)
	a = m.M
h:
	a8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = a8
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	o = f + O
	a9 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a9
	w = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	am = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
	Fn10157(m, b+560, b+384, 127168, 5564616)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	Fn9876(m, b+432, b+368, b+352, b+336, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn10157(m, b+432, b+304, 721928, 5564688)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	ba = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ba
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	r = f + q
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	if h == 0 {
		goto j
	}
	if h != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto c
	}
j:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
k:
	B = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if B == 0 {
		goto l
	}
	if B != 7 {
		goto d
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bb) != 0 {
		goto d
	}
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
e:
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+t))) = s
	n = base.F64_convert_i32_u(t)
	i = 72
f:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = n
	I = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	Fn9212(m, b+432, b+240, b+224)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = I
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if W == 0 {
		goto m
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	Fn10157(m, b+496, b+208, 212544, 5564976)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn9881(m, b+432, b+192, b+176)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	J = *(*float64)(unsafe.Add(a, uint32(b)+432))
	k = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if k == 0 {
		goto g
	}
	if k != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(J) == 0 {
		goto g
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = J
p:
	if base.I32_wrap_i64(z) == 0 {
		goto q
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn9166(m, b+432, b+64, 137896, b+48, 5565192, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	Fn10157(m, b+432, b+32, 721928, 5565264)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	bd = *(*float64)(unsafe.Add(a, uint32(b)+432))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bd
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = Fn10113(m, ah+6170, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ai)
	if base.I32_wrap_i64(F) == ag {
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn9166(m, b+432, b+16, 244040, b, 5565984, 1)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		G = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		m.G0 = b + 2640
		return
	}
a:
	return
c:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	Fn10157(m, b+544, b+288, 721928, 5564760)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	Fn10157(m, b+528, b+272, 723760, 5564832)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aA
	goto k
d:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	Fn10157(m, b+432, b+256, 750152, 5564904)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	D = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	if e == 0 {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if e != 7 {
		n = l
		i = e
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		n = l
		i = e
		goto f
	}
	goto e
m:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aM
	Fn8734(m, b+432, b+160)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	u = f + aa
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	bc = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bc
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	Fn10157(m, b+464, b+144, 721928, 5565048)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn10157(m, b+448, b+128, 723760, 5565120)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	aS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	Fn9870(m, b+432, b+112, b+96, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	goto p
r:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, b, J, K, d, q, f, i, L, r, N, O, P, Q, R, S int32
	var T, U, c, V, s, W, X, t, u, Y, v, h, Z, o, aa, ab int32
	var ac, ad, ae, af, ag, w, g, x, ah, ai, aj, ak, al, am, an int32
	var e, y, ao, ap, aq, z, A, ar, as, at, au, p, j, k, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, B, l, aF, aG, aH, C, D, n int64
	var aI, E, aJ, aK, aL, aM, F, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, G, aY, aZ, a0, a1, a2, a3, a4, H int64
	var a5, a6, a7, a8, a9, ba, bb, bc float64
	I = m.G0
	b = I - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(J-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	d = Fn10114(m, l1, 5)
	a = m.M
	q = 2
	Fn9120(m, b+576, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = f + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(L)
	r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if r != 0 {
		goto c
	}
	N = Fn10115(m, 589536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(N)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	ao = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aq
	Fn9394(m, b+592, b+368, 2344920, b+352)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	A = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	Fn9304(m, b+592, b+336, b+320, b+304)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = p
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	if base.I32_wrap_i64(j) == 0 {
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	Fn9166(m, b+544, b+288, 585576, b+272, 4525944, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if R == 0 {
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	Fn9166(m, b+528, b+256, 97168, b+240, 4526016, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if T == 0 {
		goto g
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	Fn9166(m, b+432, b+224, 6328, b+208, 4526088, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = f + d
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	s = f + V
	B = int64(*(*uint8)(unsafe.Add(a, uint32(s)+976)))
	a6 = *(*float64)(unsafe.Add(a, uint32(s)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a6
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	Fn9881(m, b+560, b+192, b+176)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn1776(m, b+432, b+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a7
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(t)
	u = f + t
	D = int64(*(*uint8)(unsafe.Add(a, uint32(u)+944)))
	a8 = *(*float64)(unsafe.Add(a, uint32(u)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn9881(m, b+432, b+144, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	E = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = a9
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = Fn10113(m, h+5131, d)
	a = m.M
	o = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(Z)
	Fn10056(m, d)
	a = m.M
	aa = Fn10113(m, h+5133, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(aa)
	Fn10056(m, d)
	a = m.M
	ab = Fn10113(m, h+5134, v)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	ac = Fn10113(m, h+5136, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad == v {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	Fn9166(m, b+592, b+112, 585576, b+96, 4528824, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn10113(m, h+5137, d)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(af)
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9166(m, b+432, b+80, 97168, b+64, 4528968, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	w = 2
	Fn9120(m, b+432, w)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	ba = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = f + base.I32_trunc_sat_f64_u(ba)
	bb = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bb
	aW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aW)
	bc = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = bc
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aX)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if x != 0 {
		goto k
	}
	ah = Fn10115(m, 589768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ah)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	Fn9394(m, b+432, b+48, 2345136, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn9166(m, b+432, b+16, 6328, b, 4529040, 1)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int64)(unsafe.Add(a, uint32(l0))) = H
		m.G0 = b + 2656
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(r)
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto l
}
func Fn1942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, ah, ai, w, c, e, aj, f, p, ak, x, y, z, al, am int32
	var A, g, an, h, q, ao, B, C, D, ap, aq, ar, E, i, as, j int32
	var r, at, F, G, H, au, av, aw, ax, I, k, ay, l, s, az, J int32
	var K, L, aA, aB, aC, N, n, aD, o, t, aE, O, P, Q, aF, aG int32
	var d, aH, aI, aJ, aK, R, S, aL, aM, aN, aO, aP, aQ, T, U, V int64
	var W, aR, aS, X, aT, aU, aV, aW, aX, aY, aZ, a0, Y, Z, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, u, v, aa, ab, bb, bc, bd, be int64
	var bf, bg, bh, bi, ac, ad, bj, bk int64
	var bl, bm, bn, bo, ae, af, bp, bq, br, bs, bt, bu float64
	ag = m.G0
	b = ag - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+496)) < 131073 {
		goto b
	}
	Fn8678(m, b+496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH == 7 {
		goto k
	}
	e = w
l:
	if e == 0 {
		f = w
		goto m
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aj
m:
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[31])))
	if int32(uint32(p)>>16) != f {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	x = c + ak
	y = p & 65535
	z = y << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	bm = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bm
n:
	R = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	Fn9881(m, b+480, b+304, b+288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto o
	}
	g = A
p:
	if g == 0 {
		h = A
		goto q
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = an
q:
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[32])))
	if int32(uint32(q)>>16) != h {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	B = c + ao
	C = q & 65535
	D = C << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	bo = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bo
r:
	T = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	W = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	Fn9870(m, b+368, b+256, b+240, b+224)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(X+-1) {
		goto s
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+368))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto e
	}
f:
	N = 0
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf == 7 {
		goto t
	}
	n = N
u:
	if n == 0 {
		o = N
		goto v
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aD
v:
	if o == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[33])))
	if int32(uint32(t)>>16) != o {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	O = c + aE
	P = t & 65535
	Q = P << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	bu = *(*float64)(unsafe.Add(a, uint32(O+Q+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bu
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	Fn9881(m, l0, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
w:
	m.G0 = b + 2544
	return
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(bl)
	goto l
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	Fn9162(m, b+384, b+320, 244960, 3175440)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(bn)
	goto p
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	Fn9162(m, b+384, b+272, 264544, 3175512)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto r
e:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	E = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aX == 7 {
		goto x
	}
	i = E
y:
	if i == 0 {
		j = E
		goto z
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
z:
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(r)>>16) != j {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + at
	G = r & 65535
	H = G << 3
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	bq = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bq
A:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	Fn9881(m, b+400, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if aw == 0 {
		goto B
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	Fn9166(m, b+384, b+144, 127912, b+128, 3175656, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	I = 0
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7 == 7 {
		goto C
	}
	k = I
D:
	if k == 0 {
		l = I
		goto E
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
E:
	if l == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[35])))
	if int32(uint32(s)>>16) != l {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + az
	K = s & 65535
	L = K << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	bs = *(*float64)(unsafe.Add(a, uint32(J+L+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = bs
F:
	u = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	aa = 4681840357837635584
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto w
s:
	if X == 0 {
		goto f
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	ar = Fn10003(m, b+208)
	a = m.M
	if ar == 0 {
		goto f
	}
	goto e
x:
	i = base.I32_trunc_sat_f64_u(bp)
	goto y
i:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a0
	Fn9162(m, b+384, b+192, 279368, 3175584)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto A
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = base.I32_trunc_sat_f64_u(br)
	goto D
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	Fn9162(m, b+384, b+112, 245008, 3175728)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto F
t:
	n = base.I32_trunc_sat_f64_u(bt)
	goto u
g:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn9162(m, b+384, b+32, 279344, 3175800)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, ag, ah, ai, l, aj, ak, al, am, an, ao, ap, n, o, p int32
	var aq, ar, as, at, au, av, aw, q, r, s, ax, ay, t, u, v int32
	var w, x, az, aA, aB, y, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, A, aQ, aR, B, C, D, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, E, a2, a3, a4, a5, F, G, a6, a7, g, H int64
	var I, J, a8, a9, ba, bb, bc, bd, K, L, be, bf, bg, bh, bi, bj int64
	var bk, bl int64
	var bm, N, O, bn, c, P, h, Q, i, R, S, T, bo, d, U, j float64
	var V, W, X, Y, f, Z, bp, e, aa, k, ab, ac, ad, ae float64
	af = m.G0
	b = af - 2672
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-(b+624)) < 131073 {
		goto c
	}
	Fn8678(m, b+624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	l = ai + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(l)+544)))
	bm = *(*float64)(unsafe.Add(a, uint32(l)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	az = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	Fn10157(m, b+592, b+416, 376, 2988096)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	Fn8763(m, b+544, b+400)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	z = 4688236491854315520
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aF
	Fn9218(m, b+576, b+384, b+368, b+352)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn9933(m, b+512, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(A+-1) {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+512))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto d
	}
e:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(B) != 4 {
		goto i
	}
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	D = 4656722014701092864
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aS
	Fn9070(m, b+496, 6, b+224, b+208)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+496))
	i = bn
j:
	R = float64(0)
	if base.F64_gt(i, R)|base.F64_lt(i, R) != 1 {
		goto f
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	Fn10157(m, b+608, b+192, 262064, 2988168)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn9886(m, b+464, b+176, b+160)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(E+-1) {
		goto k
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+464))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) != 1 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2672
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
h:
	if A == 0 {
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	an = Fn10003(m, b+256)
	a = m.M
	if an == 0 {
		goto e
	}
	goto d
i:
	if B == 1 {
		n = l5
		goto l
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	Fn9067(m, b+496, b+240)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = b + 496
l:
	c = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
n:
	i = base.F64_convert_i32_u(p & 2048)
	goto j
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		o = 0
		goto o
	}
	P = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), P)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	Q = h
q:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
o:
	p = o
	goto n
p:
	Q = base.F64_add(h, P)
	goto q
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn10157(m, b+496, b+128, 261248, 2988240)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	Fn9900(m, b+560, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+568))
	H = g & 4294967295
	if H != 4 {
		goto r
	}
	I = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	Fn9070(m, b+496, 6, b+64, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bb
	bo = *(*float64)(unsafe.Add(a, uint32(b)+608))
	X = bo
s:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	Y = float64(0)
	if base.F64_gt(X, Y) != 0 {
		goto t
	}
	f = Y
u:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	Z = float64(0)
	if base.F64_gt(f, Z)|base.F64_lt(f, Z) != 0 {
		goto v
	}
	if H != 4 {
		goto w
	}
	K = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9070(m, b+496, 6, b+16, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	bp = *(*float64)(unsafe.Add(a, uint32(b)+576))
	ac = bp
x:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	ad = float64(0)
	if base.F64_gt(ac, ad) != 0 {
		goto y
	}
	ae = ad
z:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ae
v:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto g
k:
	if E == 0 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	as = Fn10003(m, b+144)
	a = m.M
	if as != 0 {
		goto f
	}
	goto b
r:
	if g == 1 {
		q = b + 560
		goto A
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn9067(m, b+496, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = b + 496
A:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
C:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	W = base.F64_convert_i32_u(s & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = W
	X = W
	goto s
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto D
	}
	U = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), U)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto E
	}
	V = j
F:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
D:
	s = r
	goto C
E:
	V = base.F64_add(j, U)
	goto F
t:
	f = float64(1)
	goto u
w:
	if g == 1 {
		t = b + 560
		goto G
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bj
	Fn9067(m, b+496, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = b + 496
G:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
I:
	ac = base.F64_convert_i32_u(v & 2)
	goto x
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto J
	}
	aa = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aa)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto K
	}
	ab = k
L:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
J:
	v = u
	goto I
K:
	ab = base.F64_add(k, aa)
	goto L
y:
	ae = float64(1)
	goto z
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, H, I, J, h, d, K, f, c, L, p, i, N, q, O int32
	var P, Q, R, S, T, U, V, r, s, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, t, g, u, ak, al, am, an, ao, ap int32
	var aq int32
	var e, v, ar, as, at, w, x, au, av, aw, ax, o, j, k, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, y, l, aI, z, A, n, B, C int64
	var aJ, aK, aL, aM, D, aN, aO, aP, aQ, aR, aS, aT, aU, aV, E, aW int64
	var aX, aY, aZ, a0, a1, a2, F int64
	var a3, a4, a5, a6, a7, a8, a9 float64
	_ = J
	G = m.G0
	b = G - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+608)) < 131073 {
		goto b
	}
	Fn8678(m, b+608)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	J = 0
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	d = Fn10114(m, l1, 7)
	a = m.M
	K = Fn10113(m, h+5070, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + f
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(K)
	Fn10056(m, d)
	a = m.M
	p = 2
	Fn9120(m, b+576, p)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	i = f + base.I32_trunc_sat_f64_u(a3)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(N)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	if q != 0 {
		goto c
	}
	O = Fn10115(m, 586736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(O)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	Fn9394(m, b+592, b+352, 2343408, b+336)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = x
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	Fn9304(m, b+592, b+320, b+304, b+288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	if base.I32_wrap_i64(j) == 0 {
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k
	Fn9166(m, b+544, b+272, 97168, b+256, 4511688, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if S == 0 {
		goto f
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	Fn9166(m, b+528, b+240, 585576, b+224, 4511760, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if U == 0 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	Fn9166(m, b+432, b+208, 6328, b+192, 4511832, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 37
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(r)
	s = f + r
	y = int64(*(*uint8)(unsafe.Add(a, uint32(s)+880)))
	a4 = *(*float64)(unsafe.Add(a, uint32(s)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	Fn9881(m, b+432, b+176, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = a5
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	X = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4676634170280116224
	Fn10056(m, d)
	a = m.M
	Y = Fn10115(m, 586792)
	a = m.M
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	A = 4693287991869702144
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	Fn9329(m, b+432, b+144, b+128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+432))
	C = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = a6
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	ab = Fn10113(m, h+5075, d)
	a = m.M
	ac = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(ab)
	Fn10056(m, d)
	a = m.M
	ad = Fn10113(m, h+5076, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	Fn9166(m, b+592, b+112, 97168, b+96, 4512336, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, h+5077, 0)
	a = m.M
	ah = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = base.F64_convert_i32_u(ag)
	Fn10056(m, d)
	a = m.M
	ai = Fn10113(m, h+5078, d)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ai)
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn9166(m, b+432, b+80, 585576, b+64, 4513344, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aT
	t = 2
	Fn9120(m, b+560, t)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	g = f + base.I32_trunc_sat_f64_u(a7)
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = a8
	aU = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aU)
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a9
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aV)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if u != 0 {
		goto k
	}
	ak = Fn10115(m, 586912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(ak)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	Fn9394(m, b+432, b+48, 2343552, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
l:
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	Fn9166(m, b+432, b+16, 6328, b, 4513416, 1)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		F = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		*(*int64)(unsafe.Add(a, uint32(l0))) = F
		m.G0 = b + 2656
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(q)
	goto d
j:
	Fn10017(m, 42, 96824)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	Fn10017(m, 42, 96824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(u)
	goto l
}
func Fn2717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, b, N, O, P, g, f, h, k, Q, c, p, R, S, T, U int32
	var V, W, X, i, l, Y, d, q, Z, aa, ab, ac, r, ad, ae, af int32
	var j, n, ag, e, s, ah, ai, aj, ak, t, al, am, an, ao, ap, aq int32
	var ar, as int32
	var o, u, at, au, av, aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, aS, x, aT int64
	var aU, aV, aW, aX, aY, y, z, aZ, a0, a1, a2, a3, a4, a5, a6, A int64
	var a7, a8, a9, ba, bb, bc, B, bd, be, bf, bg, bh, bi, C, D, bj int64
	var bk, bl, bm, bn, bo, bp, bq, E int64
	var br, bs, F, G, bt, bu, H, I, bv, bw, J, K, bx float64
	L = m.G0
	b = L - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 4)
	a = m.M
	f = P + g
	br = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = br
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	h = b + 464
	k = b + 376
	Q = m.G0
	c = Q - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if p == 6 {
		goto m
	}
	if p != 33 {
		goto n
	}
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	Fn8721(m, c+32, c+16)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	Fn8779(m, h, c)
	a = m.M
d:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(v+-1) {
		goto o
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+464))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*float64)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(R+base.I32_trunc_sat_f64_u(bs))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(T)>>4) & 1)
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto d
e:
	Fn9120(m, b+496, 4)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	Fn10157(m, b+480, b+344, 376, 4341264)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aG
	Fn9306(m, b+448, b+328, b+312)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -2251799813685248
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aM
	Fn9895(m, b+448, b+296, b+280, b+264, 0, b+440)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+448))
	w = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bt
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto p
	}
	Fn10056(m, g)
	a = m.M
p:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	i = b + 424
	l = b + 248
	Y = m.G0
	d = Y - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if q == 6 {
		goto q
	}
	if q != 33 {
		goto r
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn8721(m, d+32, d+16)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = aS
	Fn8779(m, i, d)
	a = m.M
g:
	m.G0 = d + 48
	x = *(*int64)(unsafe.Add(a, uint32(b)+432))
	if 1 < uint64(x+-1) {
		goto s
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+424))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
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
o:
	if v == 0 {
		goto f
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	U = Fn10003(m, b+360)
	a = m.M
	if U == 0 {
		goto f
	}
	goto e
q:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*float64)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+base.I32_trunc_sat_f64_u(bu))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(ab)>>4) & 1)
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto g
h:
	r = b + 448
	Fn9120(m, r, 4)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	Fn10157(m, r, b+216, 376, 4341336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	Fn9306(m, b+448, b+200, b+184)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = -2251799813685248
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn9895(m, b+448, b+168, b+152, b+136, 0, b+416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+448))
	A = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bv
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto t
	}
	Fn10056(m, g)
	a = m.M
t:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	j = b + 400
	n = b + 120
	ag = m.G0
	e = ag - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if s == 6 {
		goto u
	}
	if s != 33 {
		goto v
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba
	Fn8721(m, e+32, e+16)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	Fn8779(m, j, e)
	a = m.M
j:
	m.G0 = e + 48
	B = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(B+-1) {
		goto w
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+400))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto b
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if x == 0 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	ac = Fn10003(m, b+232)
	a = m.M
	if ac == 0 {
		goto i
	}
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*float64)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(bw))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aj)>>4) & 1)
	goto j
v:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto j
b:
	t = b + 448
	Fn9120(m, t, 4)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	Fn10157(m, t, b+88, 376, 4341408)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = D
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9306(m, b+448, b+72, b+56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = -2251799813685248
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn9895(m, b+448, b+40, b+24, b+8, 0, b+392)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+448))
	E = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = bx
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto x
	}
	Fn10056(m, g)
	a = m.M
x:
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
	ap = Fn10113(m, ao+4156, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ap)
	m.G0 = b + 2560
	return
w:
	if B == 0 {
		goto k
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = be
	ak = Fn10003(m, b+104)
	a = m.M
	if ak == 0 {
		goto k
	}
	goto b
	goto b
}
func Fn2807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, am, b, z, p, A, an, ao, q, c, h, ap, i, r, aq, B int32
	var C, D, ar, as, E, j, at, k, s, au, F, G, H, av, I, f int32
	var aw, J, ax, ay, az, aA, aB, aC, K, L, aD, aE, N, t, u, g int32
	var O, aF, aG, P, aH, Q, aI, R, S, d, T, aJ, aK, aL, aM, U int32
	var V, l, aN, n, v, aO, W, X, Y, aP, aQ, aR, aS, aT, aU, Z int32
	var aa, w, ab, ac, aV, x, aW, aX, aY int32
	var e, aZ, a0, a1, a2, ad, ae, a3, a4, a5, a6, a7, a8, af, ag, ah int64
	var a9, ba, bb, bc, bd, be, bf, o, bg, bh, bi, bj, ai, aj, bk, bl int64
	var bm, bn, ak, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, al int64
	var bA, bB, bC, bD, bE, bF, bG float64
	_, _, _ = aE, aF, aL
	y = 0
	am = m.G0
	b = am - 2528
	m.G0 = b
	z = -1
	p = y
	A = y
j:
	if z == 1 {
		d = p
		T = A
		goto b
	}
	if 33030144 <= uint32(b+464) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(an-(b+464)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = p
	Fn8678(m, b+464)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto k
	}
	h = q
l:
	if h == 0 {
		i = q
		goto m
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ap
m:
	if i == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[39])))
	if int32(uint32(r)>>16) != i {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + aq
	C = r & 65535
	D = C << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a0
	bB = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = bB
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ae
	Fn10157(m, b+416, b+176, 263112, 3368184)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	E = 0
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto o
	}
	j = E
p:
	if j == 0 {
		k = E
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = at
q:
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[40])))
	if int32(uint32(s)>>16) != k {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + au
	G = s & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a6
	bD = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = bD
r:
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	I = 2
	Fn9120(m, b+400, I)
	a = m.M
	bE = *(*float64)(unsafe.Add(a, uint32(b)+400))
	f = c + base.I32_trunc_sat_f64_u(bE)
	aw = 1793
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	ax = Fn10115(m, 292528)
	a = m.M
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn9394(m, b+312, b+144, 2220216, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if az != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if aY != 2 {
		goto w
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
x:
	m.G0 = b + 2528
	return
a:
	aU = int32(m.ExcTag)
	bx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aU == 0 {
		goto y
	}
	m.ExcPending = 1
z:
	return
b:
	if T != 0 {
		goto A
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn9881(m, b+280, b+80, b+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 2
	aK = *(*int32)(unsafe.Add(a, _consts[42]))
	U = aK
B:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = U + -1
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk == 7 {
		goto C
	}
	l = V
D:
	if l == 0 {
		n = V
		goto E
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aN
E:
	if n == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[43])))
	if int32(uint32(v)>>16) != n {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	W = d + aO
	X = v & 65535
	Y = X << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bG = *(*float64)(unsafe.Add(a, uint32(W+Y+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+232)) = bG
F:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	bo = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	if base.I32_wrap_i64(ak) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
k:
	h = base.I32_trunc_sat_f64_u(bA)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a2
	Fn9162(m, b+360, b+192, 245536, 3368112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto n
o:
	j = base.I32_trunc_sat_f64_u(bC)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	Fn9162(m, b+344, b+160, 245536, 3368256)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(J)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	bc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn9166(m, b+296, b+112, 263112, b+96, 3368328, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	K = *(*int32)(unsafe.Add(a, _consts[42]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = L
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[44]))
	if K < aD {
		Q = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = c
	aE = 0
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	if N <= t {
		O = t
		goto H
	}
	u = t
I:
	if u != 0 {
		goto J
	}
	g = 8
K:
	if g < N {
		u = g
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = g
	O = g
H:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
	P = Fn8674(m, aG, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[45])) = P
	if P != 0 {
		goto L
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
	R = aI + Q*164 + -164
	S = b + 212
	if S == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = c
	T = 0
	goto b
L:
	aH = *(*int32)(unsafe.Add(a, _consts[42]))
	Q = aH
	goto h
J:
	g = u << 1
	goto K
M:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 1
	U = aM
	goto B
C:
	l = base.I32_trunc_sat_f64_u(bF)
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9162(m, b+232, b+48, 245536, 3368400)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	bp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn9166(m, b+216, b+32, 263112, b+16, 3368472, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	aS = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if aS != 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2524)) = d
	bv = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	Fn10015(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
y:
	Z = int32(bx)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 212
	ac = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ac == 0 {
		goto i
	}
	if ab == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if aV == ab {
		goto N
	}
	x = 0
O:
	if x != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(b)+2524))
		z = x
		p = aW
		A = aa
		goto j
	}
	Fn66(m, w, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	x = ac
	goto O
w:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto x
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, J, f, j, g, h, K, d, k, L, N, O, P int32
	var Q, R, S, T, U, l, V, W, X, Y, Z, n, e, aa, o, ab int32
	var ac, ad, ae, p, q, af, ag, ah, ai, aj, ak int32
	var c, r, al, am, s, an, ao, ap, aq, ar, t, as, at, au, av, aw int64
	var ax, ay, az, u, v, aA, aB, aC, aD, aE, aF, w, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, aO, x, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, y, a2, a3, a4, i, z, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, A int64
	var B, C, bi, bj, D, E, bk, bl, bm, bn, F float64
	G = m.G0
	b = G - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+784)) < 131073 {
		goto c
	}
	Fn8678(m, b+784)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(r+-1) {
		goto g
	}
	B = *(*float64)(unsafe.Add(a, uint32(l3)))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto b
	}
h:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2832
	return
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	bi = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	an = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = an
	g = b + 592
	h = b + 472
	K = m.G0
	d = K - 48
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	Fn8721(m, d+32, d+16)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = ar
	Fn8779(m, g, d)
	a = m.M
d:
	m.G0 = d + 48
	t = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(t+-1) {
		goto k
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+592))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if r == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	J = Fn10003(m, b+488)
	a = m.M
	if J != 0 {
		goto h
	}
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(bj))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(O)>>4) & 1)
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto d
e:
	Fn9120(m, b+736, 4)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	Fn10157(m, b+720, b+440, 376, 5475480)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	Fn9306(m, b+576, b+424, b+408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -2251799813685248
	u = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	Fn9895(m, b+768, b+392, b+376, b+360, 0, b+568)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	Fn10157(m, b+752, b+344, 593312, 5475552)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	l = f + U
	bk = *(*float64)(unsafe.Add(a, uint32(l)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bk
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aG
	Fn10157(m, b+688, b+328, 465008, 5475624)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	Fn10157(m, b+576, b+312, 592328, 5475696)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+576))
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if X != 5 {
		goto l
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	Fn9238(m, b+576, b+280)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+576))
	n = 3
	Fn9120(m, b+672, n)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+672))
	e = f + base.I32_trunc_sat_f64_u(bn)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aJ)
	aa = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bl
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693343929523765248
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if o != 0 {
		goto n
	}
	ab = Fn10115(m, 720920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+552)) = base.F64_convert_i32_u(ab)
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	aP = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	Fn9394(m, b+576, b+264, 2475240, b+248)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	Fn9870(m, b+656, b+232, b+216, b+200)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	Fn10157(m, b+640, b+184, 593496, 5475840)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = 0
	q = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+q))) = p
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn10157(m, b+624, b+168, 243488, 5475912)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = F
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = y
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn9212(m, b+576, b+152, b+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = F
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	Fn9894(m, b+608, b+120, b+104, b+88, b+72)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	Fn9870(m, b+576, b+56, b+40, b+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	Fn10015(m, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if t == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	P = Fn10003(m, b+456)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
l:
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aN
	Fn10157(m, b+576, b+296, 592344, 5475768)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto o
}
func Fn4122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, e, g, Z, aa, ab, ac, ad, o, ae, h, af, ag int32
	var r, ah, ai, s, p, t, u, q, i, aj, ak, al, am, f, v, an int32
	var j, ao, ap, aq, ar, w, x, c, as, at, y, au, av, aw, ax int32
	var d, z, ay, A, B, az, aA, aB, aC, C, aD, D, aE, aF, E, F int64
	var aG, aH, G, aI, aJ, H, aK, aL, aM, aN, I, aO, aP, aQ, k, aR int64
	var aS, J, aT, aU, aV, aW, K, L, N, O, aX, aY, aZ, a0, P, a1 int64
	var l, Q, a2, a3, a4, n, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, R, S, T, U, V, bf, bg, bh float64
	W = m.G0
	b = W - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-(b+800)) < 131073 {
		goto d
	}
	Fn8678(m, b+800)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	g = e + l1
	z = int64(*(*uint8)(unsafe.Add(a, uint32(g)+3984)))
	bd = *(*float64)(unsafe.Add(a, uint32(g)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	ay = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	Fn10157(m, b+768, b+416, 537720, 6190656)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	B = 4696011138574319616
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	be = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aD
	Fn9913(m, b+624, b+400, b+384)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(D+-1) {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+624))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto b
	}
h:
	o = 903848
e:
	ae = Fn10115(m, o)
	a = m.M
	Fn9120(m, b+720, 2)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+720))
	h = e + base.I32_trunc_sat_f64_u(V)
	af = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = base.F64_convert_i32_u(ae)
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ag)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if r != 0 {
		goto i
	}
	ah = Fn10115(m, 903944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(ah)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	aK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	Fn9394(m, b+544, b+304, 2621688, b+288)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	s = 2
	p = Fn10106(m, 0, s)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[50]))))
	q = t * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	if uint32(aj) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))) = i + u
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(i)>>4)))) = uint8(al)
	f = i
l:
	v = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	j = an + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bf = *(*float64)(unsafe.Add(a, uint32(g)+3992))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bf
	I = int64(*(*uint8)(unsafe.Add(a, uint32(g)+4000)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	Fn10157(m, b+688, b+272, 6328, 6190728)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	Fn10112(m, f, 0, b+256)
	a = m.M
	Fn9120(m, b+672, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	Fn8889(m, b+528, b+240, b+224)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if J == 0 {
		goto f
	}
	if J != 7 {
		goto m
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto f
	}
m:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aW
	Fn9328(m, b+544, b+208, b+192)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	K = 4694366200459689984
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	O = 2
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	aX = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn9432(m, b+544, b+176, b+160, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a0
	w = 1
	Fn10112(m, f, w, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(f)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	Fn10112(m, p, 0, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+p))) = w
	x = 8
	Fn9120(m, b+656, x)
	a = m.M
	bh = *(*float64)(unsafe.Add(a, uint32(b)+656))
	c = e + base.I32_trunc_sat_f64_u(bh)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(C)
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(c)+18)) = 46334466
	at = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(at)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = V
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if y != 0 {
		goto n
	}
	au = Fn10115(m, 903968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(au)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	Fn9394(m, b+544, b+96, 2621760, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
o:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	Fn9876(m, b+640, b+64, b+48, b+32, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	Fn10157(m, l0, b, 125304, 6190800)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		m.G0 = b + 2848
		return
	}
a:
	return
b:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	F = 4696011413452226560
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	Fn9913(m, b+592, b+352, b+336)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(G+-1) {
		goto p
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+592))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
q:
	o = 903880
	goto e
g:
	if D == 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	ab = Fn10003(m, b+368)
	a = m.M
	if ab != 0 {
		goto h
	}
	goto b
c:
	o = 903912
	goto e
p:
	if G == 0 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	ad = Fn10003(m, b+320)
	a = m.M
	if ad != 0 {
		goto q
	}
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(r)
	goto j
k:
	am = Fn10019(m, u, 72)
	a = m.M
	f = am
	goto l
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(y)
	goto o
}
func Fn4512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var E, a, F, G, H, I, J, d, K, L, N, O, P, i, g, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var c, ac, ad, ae, af, h, ag, j, ah, ai, aj, ak, al, am, an, k int64
	var l, ao, ap, aq, ar, as, at, n, o, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, p, e, q, r, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, s, t, aU, aV, u, v, f, w, x int64
	var y, aW, aX, aY, aZ, z, A, a0, a1, B int64
	var a2, a3, C, D, a4, a5 float64
	E = m.G0
	a = E - 2848
	m.G0 = a
	if 33030144 <= uint32(a+800) {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(F-(a+800)) < 131073 {
		goto d
	}
	Fn8678(m, a+800)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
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
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ad
	Fn10157(m, a+768, a+512, 183536, 5146656)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = af
	Fn10157(m, a+752, a+496, 268120, 5146728)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = h
	ag = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ag
	if h == 0 {
		goto b
	}
	if h != 7 {
		goto e
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(l1)
	J = *(*int32)(unsafe.Add(b, _consts[0]))
	d = J + l1
	j = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	a3 = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = j
	ah = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	aj = *(*int64)(unsafe.Add(b, uint32(l2)))
	ak = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ai
	Fn9901(m, a+624, a+480, a+464, a+448)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = an
	Fn10157(m, a+624, a+432, 244576, 5146800)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	Fn10157(m, a+624, a+416, 128016, 5146872)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ar
	Fn10157(m, a+736, a+400, 244576, 5146944)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = at
	Fn10157(m, a+720, a+384, 128040, 5147016)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(b, uint32(a)+752))
	n = *(*int64)(unsafe.Add(b, uint32(a)+728))
	D = *(*float64)(unsafe.Add(b, uint32(a)+720))
	o = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if o != 1 {
		goto f
	}
	if n != 1 {
		goto c
	}
	if base.F64_ne(C, D) != 0 {
		goto c
	}
b:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(b, uint32(l0))) = B
	m.G0 = a + 2848
	return
a:
	return
c:
	aC = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aC
	a4 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = a4
	aD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aE
	Fn10157(m, a+688, a+304, 244576, 5147088)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aG
	Fn10157(m, a+672, a+288, 128016, 5147160)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = p
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = e
	q = 7
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = e
	r = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	Fn8869(m, a+656, a+272, a+256, a+240)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aM
	Fn4509(m, a+640, a+224, a+208, a+192)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aQ
	Fn9887(m, a+624, a+176, a+160)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aR
	a5 = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = a5
	aS = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aT
	Fn10157(m, a+624, a+144, 244576, 5147232)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	Fn10157(m, a+624, a+128, 128040, 5147304)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aV
	u = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = v
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = f
	w = 7
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = f
	Fn8869(m, a+624, a+112, a+96, a+80)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = y
	aW = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	Fn4509(m, a+624, a+64, a+48, a+32)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a))) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = a1
	Fn9887(m, a+624, a+16, a)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	i = base.I32_wrap_i64(n)
	g = base.I32_wrap_i64(o)
	if g&-129 != 67 {
		goto g
	}
	if i&-129 == 67 {
		goto h
	}
g:
	if g != i {
		goto c
	}
	if g != 4 {
		goto i
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ax
	Q = Fn10146(m, a+368, a+352)
	b = m.M
	if Q != 0 {
		goto c
	}
	goto b
h:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aB
	R = Fn10130(m, a+336, a+320)
	b = m.M
	if R != 0 {
		goto b
	}
	goto c
i:
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(D) {
		goto c
	}
	goto b
	goto b
}
func Fn6103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj, j, ak int32
	var s, al, t, k, am, u, an, ao, f, l, ap, d, v, aq, ar, as int32
	var at, au, av, aw, g, n, ax, e, w, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	var c, aH, aI, x, aJ, aK, y, aL, aM, aN, z, aO, aP, aQ, p, aR int64
	var aS, aT, A, B, aU, aV, aW, aX, aY, aZ, a0, a1, a2, C, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, D, E, F, bb, q, G, H, I, J, bc int64
	var r, K, L, bd, be, bf, bg, bh, bi, bj, N, bk, bl, bm, bn, bo int64
	var bp, bq, br, O, P, bs, bt int64
	var Q, R, bu, S, T, bv, bw, h, i, bx, U, V, by, W, X float64
	Y = m.G0
	b = Y - 2656
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Z-(b+592)) < 131073 {
		goto g
	}
	Fn8678(m, b+592)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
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
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	Fn6087(m, b+2640, b+392)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(x+-1) {
		goto p
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
	if ag != 0 {
		S = float64(87784)
		goto q
	}
	ah = Fn9337(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	S = base.F64_convert_i32_u(ah)
q:
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = S
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	Fn9164(m, b+2640, b+328, b+312)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	s = j + ak
	p = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[56]))))
	T = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.F64_eq(bv, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	Fn10157(m, b+544, b+168, 392, 5868312)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(b)+552))
	h = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn9120(m, b+528, 2)
	a = m.M
	i = *(*float64)(unsafe.Add(a, uint32(b)+528))
	t = base.I32_trunc_sat_f64_u(i)
	k = j + t
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bw
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(am)
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	if u != 0 {
		goto s
	}
	an = Fn10115(m, 853008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(an)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	aU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn9394(m, b+2640, b+152, 2552208, b+136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
t:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	f = b + 448
	l = b + 120
	ap = m.G0
	d = ap - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if v == 6 {
		goto u
	}
	if v != 33 {
		goto v
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a0
	Fn8721(m, d+32, d+16)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a2
	Fn8779(m, f, d)
	a = m.M
j:
	m.G0 = d + 48
	C = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(C+-1) {
		goto w
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+448))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	Fn10017(m, 42, 243456)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 2656
	return
h:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ad + l1
	bu = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bu
	y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aM
	Fn6101(m, l0, ae, b+360, b+344)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
p:
	if x == 0 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	ac = Fn10003(m, b+376)
	a = m.M
	if ac == 0 {
		goto i
	}
	goto h
r:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	g = b + 416
	n = b + 296
	ax = m.G0
	e = ax - 48
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if w == 6 {
		goto x
	}
	if w != 33 {
		goto y
	}
	bg = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bh
	Fn8721(m, e+32, e+16)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	Fn8779(m, g, e)
	a = m.M
m:
	m.G0 = e + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(N+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+416))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto d
	}
	goto b
s:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(u)
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*float64)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(bx))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(as)>>4) & 1)
	goto j
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto j
k:
	Fn9120(m, b+512, 2)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn10157(m, b+496, b+88, 376, 5868384)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	Fn9306(m, b+2640, b+72, b+56)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = A + -1
	if 3 < uint64(D) {
		goto e
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto A
	}
	E = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(E) {
		goto B
	}
	F = E
C:
	q = F
n:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+536))
	H = G + -1
	if 3 < uint64(H) {
		goto f
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto D
	}
	I = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(I) {
		goto E
	}
	J = I
F:
	r = J
o:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	Fn9895(m, l0, b+40, b+24, b+8, 2, b+432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
w:
	if C == 0 {
		goto l
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	at = Fn10003(m, b+104)
	a = m.M
	if at == 0 {
		goto l
	}
	goto k
e:
	q = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
A:
	if base.F64_ge(h, float64(0)) == 0 {
		goto G
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
G:
	bb = Fn9997(m, h)
	a = m.M
	q = bb
	goto n
B:
	F = 9221120237041090560
	goto C
f:
	r = G<<43 | base.I64_extend_i32_u(t) | -2251799813685248
	goto o
D:
	if base.F64_ge(i, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
H:
	bc = Fn9997(m, i)
	a = m.M
	r = bc
	goto o
E:
	J = 9221120237041090560
	goto F
x:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*float64)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(by))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aA)>>4) & 1)
	goto m
y:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto m
d:
	Fn9120(m, b+560, 2)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	Fn10157(m, b+544, b+264, 376, 5868456)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn9306(m, b+2640, b+248, b+232)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -536561673501656
	O = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn9895(m, l0, b+216, b+200, b+184, 1, b+408)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
z:
	if N == 0 {
		goto b
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	aB = Fn10003(m, b+280)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, c, p, ac, ad, ae, af, ag, q, d, ah, e, j int32
	var ai, r, s, t, aj, ak, u, f, al, g, k, am, v, w, x, an int32
	var y, ao, ap, aq, z, h, ar, i, l, as, A, B, C, at, au, av int32
	var D, aw, ax, ay int32
	var E, F, az, aA, aB, G, H, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, I, aO, aP, aQ, aR, aS, aT, J, K, aU, aV, aW, aX int64
	var aY, aZ, L, a0, a1, a2, a3, a4, a5, N, a6, a7, a8, a9, ba, bb int64
	var bc, O, P, bd, be, bf, bg, bh, bi, bj, bk, bl, Q int64
	var bm, R, S, bn, bo, bp, bq, n, br, T, U, V, bs, bt, bu, o float64
	var bv, W, X, Y float64
	Z = m.G0
	b = Z - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+496)) < 131073 {
		goto g
	}
	Fn8678(m, b+496)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = c + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	bm = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	Fn10157(m, b+448, b+320, 376, 3637536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	Fn8763(m, b+400, b+304)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = 4688786385107156992
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	Fn9218(m, b+432, b+288, b+272, b+256)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	Fn9876(m, b+368, b+240, b+224, b+208, b+192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(I+-1) {
		goto l
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+368))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto e
	}
f:
	Y = float64(1)
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = Y
	m.G0 = b + 2544
	return
a:
	return
e:
	q = 0
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 7 {
		goto n
	}
	d = q
o:
	if d == 0 {
		e = q
		goto p
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = ah
p:
	if e == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(j)>>16) != e {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	r = c + ai
	s = j & 65535
	t = s << 3
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	bo = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bo
q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aV
	Fn9881(m, b+416, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto r
	}
	f = u
s:
	if f == 0 {
		g = u
		goto t
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = al
t:
	if g == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[60])))
	if int32(uint32(k)>>16) != g {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + am
	w = k & 65535
	x = w << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	bq = *(*float64)(unsafe.Add(a, uint32(v+x+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bq
u:
	L = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a0
	if base.I32_wrap_i64(L) != 195 {
		goto c
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if a1 != 1 {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ge(n, float64(0)) == 0 {
		goto c
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = c + base.I32_trunc_sat_f64_u(br)
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(n, base.F64_convert_i32_s(ao)) == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y+base.I32_trunc_sat_f64_u(n))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	T = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = T
	V = T
v:
	if base.F64_eq(V, float64(37)) != 0 {
		goto j
	}
b:
	Y = float64(0)
	goto m
l:
	if I == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	ag = Fn10003(m, b+176)
	a = m.M
	if ag != 0 {
		goto f
	}
	goto e
n:
	d = base.I32_trunc_sat_f64_u(bn)
	goto o
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aT
	Fn9162(m, b+352, b+160, 264744, 3637608)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto q
r:
	f = base.I32_trunc_sat_f64_u(bp)
	goto s
i:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	Fn9162(m, b+352, b+112, 45304, 3637680)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
j:
	z = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 7 {
		goto w
	}
	h = z
x:
	if h == 0 {
		i = z
		goto y
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ar
y:
	if i == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[61])))
	if int32(uint32(l)>>16) != i {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + as
	B = l & 65535
	C = B << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a7
	bt = *(*float64)(unsafe.Add(a, uint32(A+C+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = bt
z:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if bc != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	bu = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_add(bu, float64(1))
B:
	av = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if av != 195 {
		goto d
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bh != 1 {
		goto d
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ge(o, float64(0)) == 0 {
		goto d
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+448))
	D = c + base.I32_trunc_sat_f64_u(bv)
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(o, base.F64_convert_i32_s(aw)) == 0 {
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(o))+4)))
	X = base.F64_convert_i32_u(ax)
C:
	if base.F64_eq(X, float64(37)) != 0 {
		goto f
	}
	goto b
D:
	if base.I32_wrap_i64(N) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(U) != 37 {
		goto b
	}
	goto j
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	Fn9869(m, b+464, b+96, b+80)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+464))
	N = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if N != 1 {
		goto D
	}
	V = U
	goto v
w:
	h = base.I32_trunc_sat_f64_u(bs)
	goto x
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn9162(m, b+352, b+64, 45304, 3637752)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto z
A:
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = O
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	bd = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn9558(m, b+352, b+48, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	goto B
E:
	if base.I32_wrap_i64(Q) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(W) == 37 {
		goto f
	}
	goto b
d:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn9869(m, b+352, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if Q != 1 {
		goto E
	}
	X = W
	goto C
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, h, d, E, F, G, l, f, H, I, n, J, K int32
	var L, o, g, N, O, p, P, Q, R, S, T, q, i, U, r, V int32
	var W, X, Y, s, e, Z, t, aa, ab int32
	var c, ac, ad, ae, af, ag, ah, ai, aj, u, ak, al, am, an, ao, ap int64
	var aq, ar, as, v, at, au, av, aw, ax, w, x, ay, az, j, aA, aB int64
	var aC, aD, aE, aF, aG, y, aH, aI, aJ, aK, aL, k, aM, aN, aO, aP int64
	var aQ, aR, aS, z, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, A, a7, a8, a9, ba float64
	B = m.G0
	b = B - 2688
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(C-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	aW = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = aW
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	Fn10157(m, b+2672, b+320, 621792, 4642224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn2992(m, b+2656, l1, b+304, b+288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	aY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	l = 5
	Fn9120(m, b+432, l)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+432))
	f = h + base.I32_trunc_sat_f64_u(aZ)
	H = 49922
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(H)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = aY
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	if n != 0 {
		goto c
	}
	J = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(J)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	Fn9394(m, b+2640, b+272, 2378112, b+256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	an = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	Fn10157(m, b+2672, b+240, 128032, 4832016)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	as = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	o = 5
	Fn9120(m, b+528, o)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	g = h + base.I32_trunc_sat_f64_u(a2)
	N = 49922
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(N)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = a1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	if p != 0 {
		goto e
	}
	P = Fn10115(m, 641856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(P)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	Fn9394(m, b+2672, b+224, 2395104, b+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	Fn3499(m, b+2672, l1, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l1)
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	a5 = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a5
	Fn9120(m, b+496, 2)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	aA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn9876(m, b+2672, b+176, b+160, b+144, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	q = 3
	Fn9120(m, b+480, q)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+480))
	i = h + base.I32_trunc_sat_f64_u(A)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(S)
	U = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693353069214171136
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = a4
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = a6
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	if r != 0 {
		goto g
	}
	V = Fn10115(m, 641912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(V)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	aH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	Fn9394(m, b+2672, b+112, 2395176, b+96)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aK
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = a7
	aL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	Fn9120(m, b+448, 2)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	aM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn9876(m, b+2672, b+80, b+64, b+48, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	a9 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))))
	s = 5
	Fn9120(m, l0, s)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = h + base.I32_trunc_sat_f64_u(ba)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aS)
	Z = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = A
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a3
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = a8
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	if t != 0 {
		goto i
	}
	aa = Fn10115(m, 641952)
	a = m.M
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(aa)
	aT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn9394(m, b+2672, b+16, 2395248, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	m.G0 = b + 2688
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(n)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(r)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto j
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, l, n, k, f, ab, ac, ad, ae, d, o, af, g, ag, ah, ai int32
	var e, aj, ak, al, am, an int32
	var c, p, ao, ap, aq, ar, q, r, as, at, au, av, aw, ax, ay, az int64
	var s, aA, aB, aC, aD, t, u, aE, aF, v, aG, aH, aI, aJ, w, x int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, h, aW, y, aX int64
	var aY, aZ, i, z, A, B, a0, j, C, D, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, E, a9, ba, bb, bc, bd, F int64
	var be, G, H, I, J, bf, bg, bh float64
	K = m.G0
	b = K - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p == c {
		goto e
	}
	if p != 7 {
		goto g
	}
	be = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(be) == 0 {
		goto e
	}
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	Fn10157(m, b+848, b+512, 460016, 4135920)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ar
	Fn10157(m, b+832, b+496, 460032, 4135992)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	r = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	Fn9900(m, b+816, b+480, b+464)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = av
	Fn10157(m, b+800, b+448, 107536, 4136064)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	Fn9881(m, b+656, b+432, b+416)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(s+-1) {
		goto h
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+656))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto f
	}
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2912
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aD
	Fn10157(m, b+640, b+384, 214592, 4136136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	aE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	Fn9886(m, b+624, b+368, b+352)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(v+-1) {
		goto i
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+624))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) != 1 {
		goto c
	}
	goto b
h:
	if s == 0 {
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	T = Fn10003(m, b+400)
	a = m.M
	if T == 0 {
		goto b
	}
	goto f
c:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	Fn10157(m, b+640, b+320, 214592, 4136208)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	aK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	Fn9887(m, b+640, b+304, b+288)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	Fn10157(m, b+640, b+272, 456384, 4136280)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aR
	aa = 2
	l = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[50]))))
	k = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	if uint32(ab) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = f + n
	ac = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(f)>>4)))) = uint8(ad)
	d = f
k:
	o = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	g = af + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aT
	Fn10157(m, b+784, b+256, 214592, 4136352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	ah = 0
	Fn10112(m, d, ah, b+240)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ai + l1
	bf = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bf
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	bg = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bg
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	Fn9870(m, b+736, b+224, b+208, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(e)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bh
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	z = 4682412653639892992
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = A
	B = int64(*(*uint8)(unsafe.Add(a, uint32(e)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn9870(m, b+704, b+176, b+160, b+144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	C = 4683517662825807872
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	Fn9933(m, b+560, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	Fn10112(m, d, 1, b+48)
	a = m.M
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(d)
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	Fn9870(m, b+640, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	if v == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	W = Fn10003(m, b+336)
	a = m.M
	if W != 0 {
		goto b
	}
	goto c
j:
	ae = Fn10019(m, n, 72)
	a = m.M
	d = ae
	goto k
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, t, d, g, W, h, o, X, u, v, w, Y, Z int32
	var x, i, aa, j, p, ab, y, z, A, ac, ad, k, e, ae, af, ag int32
	var B, ah, ai, aj, ak, al, am, an, ao, C, l, ap, n, q, aq, D int32
	var E, F, ar, as, at int32
	var c, au, av, aw, ax, G, H, ay, az, aA, aB, aC, aD, I, J, K int64
	var L, aE, aF, N, aG, aH, O, aI, aJ, aK, P, Q, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, r, s, R, S, a7, a8, a9, ba int64
	var bb, bc, bd, be, f, bf, bg, bh float64
	_, _ = ae, af
	T = m.G0
	b = T - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+592)) < 131073 {
		goto d
	}
	Fn8678(m, b+592)
	a = m.M
	V = m.ExcPending
	if V != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto i
	}
	g = t
j:
	if g == 0 {
		h = t
		goto k
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = W
k:
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[68])))
	if int32(uint32(o)>>16) != h {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + X
	v = o & 65535
	w = v << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	bc = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bc
l:
	G = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	Fn9881(m, b+576, b+352, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aA == 7 {
		goto m
	}
	i = x
n:
	if i == 0 {
		j = x
		goto o
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aa
o:
	if j == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[69])))
	if int32(uint32(p)>>16) != j {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	y = d + ab
	z = p & 65535
	A = z << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	be = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = be
p:
	I = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = I
	Fn10157(m, b+544, b+304, 97528, 3514992)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+544))
	K = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if K != 1 {
		goto q
	}
	if base.F64_eq(f, float64(136)) != 0 {
		goto b
	}
	if base.F64_eq(f, float64(137)) != 0 {
		goto b
	}
	if base.F64_eq(f, float64(135)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(85)) != 0 {
		goto c
	}
b:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	B = d + l1
	bf = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bf
	O = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	Fn10157(m, b+496, b+208, 376, 3515064)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	Fn8763(m, b+416, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	Q = 4688513293906608128
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aO
	Fn9218(m, b+480, b+176, b+160, b+144)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn9881(m, b+464, b+128, b+112)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if al == 0 {
		goto r
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	Fn9166(m, b+448, b+96, 174056, b+80, 3515136, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
s:
	C = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto t
	}
	l = C
u:
	if l == 0 {
		n = C
		goto v
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = ap
v:
	if n == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[70])))
	if int32(uint32(q)>>16) != n {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	D = d + aq
	E = q & 65535
	F = E << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	bh = *(*float64)(unsafe.Add(a, uint32(D+F+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bh
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	R = 4682160315721318400
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		m.G0 = b + 2640
		return
	}
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(bb)
	goto j
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	Fn9162(m, b+448, b+368, 244960, 3514848)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
m:
	i = base.I32_trunc_sat_f64_u(bd)
	goto n
f:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	Fn9162(m, b+448, b+320, 245536, 3514920)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
r:
	Fn10017(m, 42, 96824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aY
	Fn10155(m, b+528, b+256, 227976, 3515208, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn9881(m, b+448, b+240, b+224)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto s
c:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	N = 4635752128936148992
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	ag = Fn10154(m, b+288, b+272)
	a = m.M
	if ag == 0 {
		goto w
	}
	goto b
q:
	k = base.I32_trunc_sat_f64_u(f)
	e = base.I32_wrap_i64(K)
	ae = base.B2i32(e != 1)
	if e != 1 {
		goto x
	}
	if k == 136 {
		goto b
	}
x:
	if e != 1 {
		goto y
	}
	if k == 137 {
		goto b
	}
y:
	af = base.B2i32(e != 1)
	if e != 1 {
		goto z
	}
	if k == 135 {
		goto b
	}
z:
	if e != 1 {
		goto c
	}
	if k == 85 {
		goto b
	}
	goto c
t:
	l = base.I32_trunc_sat_f64_u(bg)
	goto u
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn9162(m, b+448, b+64, 245008, 3515280)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, u, c, e, f, ae, g, l, af, v, w, x, ag int32
	var ah, n, y, h, ai, i, o, aj, z, A, B, ak, C, D, E, j int32
	var al, k, p, am, F, G, H, an, ao, ap, aq, ar, as, at, q, r int32
	var au, av int32
	var d, I, aw, ax, ay, J, K, L, N, az, aA, O, aB, aC, aD, P int64
	var aE, aF, aG, aH, aI, aJ, Q, aK, aL, R, aM, aN, aO, aP, S, aQ int64
	var aR, aS, aT, aU, aV, aW, T, U, aX, aY, aZ, a0, a1, V, a2, a3 int64
	var a4, a5, a6, a7, a8, W, a9, ba, bb, bc, X, bd, be int64
	var Y, bf, s, bg, bh, t, bi, Z, aa, bj, bk, bl, bm float64
	ab = m.G0
	b = ab - 2640
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+576)) < 131073 {
		goto c
	}
	Fn8678(m, b+576)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	Y = *(*float64)(unsafe.Add(a, uint32(e)+8))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = Y
	if I == 7 {
		goto h
	}
	f = u
i:
	if f == 0 {
		g = u
		goto j
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = ae
j:
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[71])))
	if int32(uint32(l)>>16) != g {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	v = c + af
	w = l & 65535
	x = w << 3
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aw
	bf = *(*float64)(unsafe.Add(a, uint32(v+x+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bf
k:
	J = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	L = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	Fn9870(m, b+2624, b+336, b+320, b+304)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = s
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	O = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = O
	y = 0
	if n == 7 {
		goto l
	}
	h = y
m:
	if h == 0 {
		i = y
		goto n
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = ai
n:
	if i == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[72])))
	if int32(uint32(o)>>16) != i {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	z = c + aj
	A = o & 65535
	B = A << 3
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aB
	bg = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = bg
	t = s
	P = O
	D = n
o:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = t
	E = 0
	if D&255 == 7 {
		goto p
	}
	j = E
q:
	if j == 0 {
		k = E
		goto r
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = al
r:
	if k == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[73])))
	if int32(uint32(p)>>16) != k {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + am
	G = p & 65535
	H = G << 3
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aG
	bi = *(*float64)(unsafe.Add(a, uint32(F+H+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = bi
s:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	if base.I32_wrap_i64(Q) != 6 {
		goto t
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn8778(m, b+400, b+192)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(R+-1) {
		goto u
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto b
	}
g:
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	bm = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bm
	at = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	q = Fn10049(m, at, 72)
	a = m.M
	r = c + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(q)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	Fn9302(m, b+496, b+96, b+80, b+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
w:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	X = 4688990069636202496
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		m.G0 = b + 2640
		return
	}
a:
	return
h:
	f = base.I32_trunc_sat_f64_u(Y)
	goto i
d:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ay
	Fn9162(m, b+2624, b+352, 268080, 3554952)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto k
l:
	h = base.I32_trunc_sat_f64_u(s)
	goto m
e:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aD
	Fn9162(m, b+2624, b+288, 305432, 3555024)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	t = bh
	P = base.I64_extend_i32_u(C) & 255
	D = C
	goto o
p:
	j = base.I32_trunc_sat_f64_u(t)
	goto q
f:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn9162(m, b+416, b+272, 306640, 3555096)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto s
t:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aW
	Fn10157(m, b+2624, b+256, 207472, 6208440)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	T = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	bl = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	U = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	Fn9870(m, b+512, b+240, b+224, b+208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto w
b:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	Fn10157(m, b+480, b+160, 207472, 3555168)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bj
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	aU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	Fn9870(m, b+496, b+144, b+128, b+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto v
u:
	if R == 0 {
		goto g
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	ao = Fn10003(m, b+176)
	a = m.M
	if ao == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn7401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, j, k, l, f, P, n, o, Q, R, S, T, U int32
	var V, W, X, Y, d, e, p, Z, aa, ab, ac, ad, ae, af int32
	var c, ag, ah, ai, aj, ak, al, am, an, g, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, q, r, aF, aG, h int64
	var s, t, u, v, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, w, aR int64
	var aS, aT, aU, aV, aW, aX, i, aY, aZ, a0, x, y, z, A, B, C int64
	var D, E, a1, a2, a3, a4, F, G, a5, a6, a7, a8 int64
	var H, I, J, K float64
	L = m.G0
	b = L - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+656)) < 131073 {
		goto c
	}
	Fn8678(m, b+656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn10106(m, j, 2)
	a = m.M
	f = k + l
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(l)
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	P = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	n = b + 496
	o = b + 464
d:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aj
	Fn10157(m, b+592, b+352, 130592, 4171920)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	Fn10157(m, b+528, b+336, 456616, 4171992)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	ao = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ao
	if 1 < uint64(g+-1) {
		goto g
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+592))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto e
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto h
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	u = 4691225651653378048
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn9303(m, b+560, b+256, b+240, 451046371)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	Fn9870(m, b+528, b+224, b+208, b+192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
i:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aX
	Fn10157(m, l0, b+128, 428544, 4171848)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	if 1 < uint64(i+-1) {
		goto j
	}
	J = *(*float64)(unsafe.Add(a, uint32(l0)))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto d
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ac == 0 {
		goto k
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	z = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn9303(m, b+528, b+96, b+80, -2121884290)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	D = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	Fn9870(m, b+528, b+64, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
l:
	m.G0 = b + 2704
	return
a:
	return
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Fn10157(m, b+576, b+304, 430920, 4172064)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if at&4294967167 != 67 {
		goto m
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = av
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if aA&4294967167 != 67 {
		goto o
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aC
p:
	q = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(o))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(n))) = r
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = q
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 4672772685443366912
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	Fn10143(m, b+608, 5, b+448)
	a = m.M
	goto b
g:
	if g == 0 {
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	S = Fn10003(m, b+320)
	a = m.M
	if S == 0 {
		goto b
	}
	goto e
m:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	Fn9072(m, b+528, b+288)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aE
	Fn9072(m, b+528, b+272)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto p
h:
	d = Fn10049(m, P, 72)
	a = m.M
	e = k + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	Fn10109(m, d, p, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(d)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	Fn8742(m, b+528, b+160, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	goto i
j:
	if i == 0 {
		goto f
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	ab = Fn10003(m, b+112)
	a = m.M
	if ab != 0 {
		goto d
	}
	goto f
k:
	F = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn9192(m, b+528, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto l
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, s, c, e, aa, f, o, ab, t, u, v, ac, ad int32
	var ae, af, w, g, ag, h, p, ah, x, y, z, ai, A, aj, ak, B int32
	var i, al, j, q, am, C, D, E, an, F, ao, k, ap, G, aq, ar int32
	var as, H, l, at, n, r, au, I, J, K, av, aw int32
	var d, ax, ay, az, aA, L, N, aB, aC, O, aD, aE, aF, aG, aH, aI int64
	var aJ, aK, aL, aM, P, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, Q, a2, a3, R, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, S, T, bl, bm, U int64
	var bn, bo, V, W, bp, bq, br, bs, bt, bu, bv, bw, bx, by float64
	X = m.G0
	b = X - 2544
	m.G0 = b
	if 33030144 <= uint32(b+496) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Y-(b+496)) < 131073 {
		goto c
	}
	Fn8678(m, b+496)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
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
	s = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ax == 7 {
		goto j
	}
	e = s
k:
	if e == 0 {
		f = s
		goto l
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aa
l:
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[74])))
	if int32(uint32(o)>>16) != f {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + ab
	u = o & 65535
	v = u << 3
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	bo = *(*float64)(unsafe.Add(a, uint32(t+v+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bo
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aC
	Fn9886(m, b+384, b+336, b+320)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(O+-1) {
		goto n
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+384))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto e
	}
b:
	H = 0
	bx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bh == 7 {
		goto o
	}
	l = H
p:
	if l == 0 {
		n = H
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = at
q:
	if n == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[75])))
	if int32(uint32(r)>>16) != n {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	I = c + au
	J = r & 65535
	K = J << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bi
	by = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = by
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	Fn9887(m, b+400, b+16, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
		m.G0 = b + 2544
		return
	}
a:
	return
j:
	e = base.I32_trunc_sat_f64_u(bn)
	goto k
d:
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	Fn9162(m, b+400, b+352, 268880, 3463944)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
e:
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	af = Fn10129(m, b+288, 6328, 7)
	a = m.M
	if af == 0 {
		goto r
	}
	w = 0
	bp = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto s
	}
	g = w
t:
	if g == 0 {
		h = w
		goto u
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ag
u:
	if h == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[76])))
	if int32(uint32(p)>>16) != h {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + ah
	y = p & 65535
	z = y << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	bq = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bq
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	A = c + l1
	br = *(*float64)(unsafe.Add(a, uint32(A)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = br
	P = int64(*(*uint8)(unsafe.Add(a, uint32(A)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aN
	Fn10157(m, b+432, b+256, 234720, 3464088)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	Fn9876(m, b+400, b+240, b+224, b+208, b+192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
n:
	if O == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aE
	ae = Fn10003(m, b+304)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto e
r:
	B = 0
	bs = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aW == 7 {
		goto w
	}
	i = B
x:
	if i == 0 {
		j = B
		goto y
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = al
y:
	if j == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[77])))
	if int32(uint32(q)>>16) != j {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	C = c + am
	D = q & 65535
	E = D << 3
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	bt = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = bt
z:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	F = c + l1
	bu = *(*float64)(unsafe.Add(a, uint32(F)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = bu
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(F)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+432, b+160, 234752, 3464232)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l4)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+416, 2)
	a = m.M
	bw = *(*float64)(unsafe.Add(a, uint32(b)+416))
	k = c + base.I32_trunc_sat_f64_u(bw)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = bv
	ap = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ap)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if G != 0 {
		goto A
	}
	aq = Fn10115(m, 296016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aq)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	Fn9394(m, b+400, b+144, 2222088, b+128)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
B:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	Fn9933(m, b+400, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
s:
	g = base.I32_trunc_sat_f64_u(bp)
	goto t
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	Fn9162(m, b+400, b+272, 245448, 3464016)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto v
w:
	i = base.I32_trunc_sat_f64_u(bs)
	goto x
i:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9162(m, b+400, b+176, 245448, 3464160)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(G)
	goto B
o:
	l = base.I32_trunc_sat_f64_u(bx)
	goto p
f:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	Fn9162(m, b+400, b+32, 268880, 3464304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn7926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, d, g, f, J, o, K, p, h, L, i, n, N int32
	var q, r, s, O, t, P, Q, u, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	var c, v, w, x, af, ag, ah, ai, aj, ak, al, j, am, an, ao, ap int64
	var aq, ar, as, at, au, k, av, aw, ax, ay, az, aA, aB, aC, y, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, z, e, A, B, C, D, aV, aW, l, aX, aY, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, a7, a8 int64
	var a9, ba, bb, bc, bd, be, bf, E, F float64
	G = m.G0
	b = G - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn10114(m, l1, 2)
	a = m.M
	f = d + g
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a9
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto i
	}
	Fn10056(m, g)
	a = m.M
i:
	ba = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ba
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto j
	}
	Fn10056(m, g)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	o = d + J
	bb = *(*float64)(unsafe.Add(a, uint32(o)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = bb
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = af
	Fn9164(m, b+624, b+464, b+448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto k
	}
	p = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ai == 7 {
		goto l
	}
	h = p
m:
	if h == 0 {
		i = p
		goto n
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = L
n:
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[79])))
	if int32(uint32(n)>>16) != i {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	q = d + N
	r = n & 65535
	s = r << 3
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	be = *(*float64)(unsafe.Add(a, uint32(q+s+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = be
o:
	j = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	am = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = am
	if j == 0 {
		goto e
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+720))
	t = base.I32_trunc_sat_f64_u(bf)
	if j != 7 {
		goto p
	}
	if t == 0 {
		goto e
	}
p:
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	Q = Fn10113(m, P+3818, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(Q)
	u = base.I32_wrap_i64(j)
	if u == 81 {
		goto q
	}
	if u != 72 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	if R == 0 {
		goto s
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ao
	Fn10157(m, b+656, b+272, 266656, 4232832)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn9870(m, b+672, b+256, b+240, b+224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
t:
	az = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto u
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	Fn10004(m, l0, b+96, b+80)
	a = m.M
v:
	m.G0 = b + 2784
	return
a:
	return
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a2
	goto f
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	Fn9629(m, b+672, b+320, b+304, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	A = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	B = 4691805781475983360
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	D = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9125(m, b+592, b+64, b+48, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b))) = aW
	Fn10015(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = base.I32_trunc_sat_f64_u(bd)
	goto m
d:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = al
	Fn9162(m, b+624, b+432, 3128, 4231824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto o
r:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	Fn10157(m, b+640, b+160, 266656, 6240552)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aU
	Fn9870(m, b+688, b+144, b+128, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
q:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	Fn8778(m, b+496, b+416)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(y+-1) {
		goto w
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto h
	}
	goto b
s:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	av = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9195(m, b+672, b+208, b+192, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto t
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	Fn10157(m, b+656, b+384, 266656, 4232904)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aM
	Fn9870(m, b+672, b+368, b+352, b+336)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
w:
	if y == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aE
	V = Fn10003(m, b+400)
	a = m.M
	if V == 0 {
		goto b
	}
	goto h
u:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8
	goto v
}
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, K, l, n, h, o, i, L, p, j, N, O, q int32
	var c, P, Q, R, r, S, T, U, V, W, X, Y, Z, s, aa, ab int32
	var e, ac, ad, t, u, ae, af, ag, ah, ai, aj, v, w, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, k, d, au, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, x, y, aK, z, aL, aM, aN int64
	var f, aO, aP, aQ, aR, aS, aT, aU, A, B, C, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, D, E, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg int64
	var bh, F, G, g, bi float64
	H = m.G0
	b = H - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+576)) < 131073 {
		goto h
	}
	Fn8678(m, b+576)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	K = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(bh)
	h = l + n
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = K
m:
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	Fn8035(m, b+544, l1, b+400, b+384, b+368, b+352)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+544))
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	G = *(*float64)(unsafe.Add(a, uint32(b)+560))
	w = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if w != 1 {
		goto n
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(F, G) != 0 {
		goto c
	}
b:
	as = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = at
	if 1 < uint32(i) {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if o != 72 {
		goto o
	}
	if k != 1 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto j
	}
	c = base.I32_trunc_sat_f64_u(g)
p:
	if 2147483646 < uint32(c) {
		goto k
	}
	if base.F64_ne(g, base.F64_convert_i32_u(c)) != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(P) <= uint32(c) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Q) <= uint32(c) {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+R+c<<3)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = y
	aK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	if base.I32_wrap_i64(y) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(n)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	Fn9424(m, b+512, b+176, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	f = 1
g:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	W = Fn10129(m, b+160, 111648, 1)
	a = m.M
	if W != 0 {
		goto s
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
l:
	m.G0 = b + 2624
	return
a:
	return
c:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
	goto l
t:
	D = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn8037(m, b+512, l1, b+80, b+64, b+48, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn8038(m, l0, l1, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto l
n:
	p = base.I32_wrap_i64(v)
	j = base.I32_wrap_i64(w)
	if j&-129 != 67 {
		goto u
	}
	if p&-129 == 67 {
		goto v
	}
u:
	if j != p {
		goto b
	}
	if j != 4 {
		goto w
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	N = Fn10146(m, b+336, b+320)
	a = m.M
	if N == 0 {
		goto c
	}
	goto b
w:
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(G) {
		goto c
	}
	goto b
v:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	O = Fn10130(m, b+304, b+288)
	a = m.M
	if O == 0 {
		goto b
	}
	goto c
i:
	s = i + 1
	if s != 3 {
		i = s
		goto m
	}
	goto t
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = x
	goto f
d:
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	Fn9878(m, b+480, b+240, b+224)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aJ
	f = k
	goto g
o:
	if o&-129 != 67 {
		goto d
	}
	if k != 1 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn9060(m, b+480, b+272, b+256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	f = 1
	goto g
j:
	if base.F64_gt(g, float64(0)) != 0 {
		goto x
	}
	q = 0
y:
	c = q
	goto p
x:
	q = -1
	goto y
k:
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	Fn9878(m, b+528, b+208, b+192)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 1
	goto g
q:
	if d&4398046511104 != 0 {
		r = b + 480
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
s:
	if base.I32_wrap_i64(f) == 1 {
		A = f
		goto z
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aT
	Fn9067(m, b+560, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+568)))
	A = aU
z:
	if base.I32_wrap_i64(A) != 4 {
		goto A
	}
	B = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn9085(m, b+448, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	Fn9070(m, b+480, 0, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	goto i
A:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	bi = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_add(bi, float64(1))
	goto B
}
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, U, V, s, d, i, W, j, l, X, t, u, v, Y, Z int32
	var aa, w, n, x, o, y, e, z, ab, ac, A, ad, p, ae, af, ag int32
	var B, ah, ai, aj, h, ak, al, am, k, q, an, C, D, E, ao, ap int32
	var aq int32
	var c, ar, as, at, au, F, G, av, aw, ax, ay, az, aA, H, I, aB int64
	var aC, aD, aE, aF, f, aG, aH, aI, aJ, g, J, K, aK, aL, aM, aN int64
	var aO, L, N, O, aP, P, aQ, r, aR, Q, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, R, S, bi, bj, bk float64
	T = m.G0
	b = T - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(U-(b+432)) < 131073 {
		goto h
	}
	Fn8678(m, b+432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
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
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ar == 7 {
		goto n
	}
	i = s
o:
	if i == 0 {
		j = s
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = W
p:
	if j == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[80])))
	if int32(uint32(l)>>16) != j {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	t = d + X
	u = l & 65535
	v = u << 3
	as = int64(*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	be = *(*float64)(unsafe.Add(a, uint32(t+v+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = be
q:
	F = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aA
	Fn9876(m, b+320, b+256, b+240, b+224, b+208)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	bf = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if I == 72 {
		goto r
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	Fn9115(m, b+416, b+192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aE
	Fn10116(m, b+176)
	a = m.M
r:
	w = base.I32_trunc_sat_f64_u(bf)
	n = d + w
	x = 0
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aF == 7 {
		goto s
	}
	o = x
t:
	y = d + o
	e = x
j:
	if I != 72 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z <= e {
		goto b
	}
	if uint32(z) <= uint32(e) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ab) <= uint32(e) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int64)(unsafe.Add(a, uint32(d+ac+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	aP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	if base.I32_wrap_i64(O) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(w)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	Fn9424(m, b+384, b+112, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
w:
	h = e + 1
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	if r == 0 {
		goto x
	}
	if r != 7 {
		goto k
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.I32_trunc_sat_f64_u(bj) != 0 {
		goto k
	}
x:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
y:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aX
	al = Fn10129(m, b+80, 97696, 15)
	a = m.M
	if al == 0 {
		e = h
		goto j
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aZ
	if o != 0 {
		goto z
	}
	k = 0
A:
	if k == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+3104880+k<<2&28)))
	if int32(uint32(q)>>16) != k {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+12))
	C = d + an
	D = q & 65535
	E = D << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	bk = *(*float64)(unsafe.Add(a, uint32(C+E+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bk
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	Fn10157(m, b+336, b+48, 130952, 3104952)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	Fn9870(m, b+320, b+32, b+16, b)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		e = h
		goto j
	}
a:
	return
n:
	i = base.I32_trunc_sat_f64_u(bd)
	goto o
i:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	Fn9162(m, b+320, b+272, 269504, 3104736)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
s:
	o = base.I32_trunc_sat_f64_u(bg)
	goto t
c:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	goto d
b:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if aM != 0 {
		goto B
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(bi) == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	Fn9116(m, b+320, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
C:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2480
	return
u:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aH
	Fn9207(m, b+320, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	bh = *(*float64)(unsafe.Add(a, uint32(b)+416))
	p = d + base.I32_trunc_sat_f64_u(bh)
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ae) < 3 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(af) <= 2 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+ag)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
g:
	K = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(K+-1) {
		goto E
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+288))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		h = e
		goto e
	}
	goto b
v:
	if f&4398046511104 != 0 {
		A = b + 320
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	goto g
D:
	if g&4398046511104 != 0 {
		B = b + 288
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
E:
	if K == 0 {
		h = e
		goto e
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	ah = Fn10003(m, b+144)
	a = m.M
	if ah == 0 {
		h = e
		goto e
	}
	goto b
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	Fn10157(m, b+368, b+96, 97528, 3104808)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aV
	goto y
z:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	k = am
	goto A
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	Fn9162(m, b+320, b+64, 269528, 3104880)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, y, G, s, aj, ak, al, am, H, f, I, J, K, L, g, N int64
	var O, P, an, ao, ap, aq, ar, as, d, at, au, Q, R, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, h, aL, S int64
	var t, aM, T int64
	var aN, b, aO, e, l, aP, z, U, i, A, u, v, B, V, aQ, aR int32
	var w, j, aS, aT, aU, W, aV, aW, aX, X, n, x, aY, c, Y, aZ int32
	var a0, a1, o, p, C, q, D, Z, a2, a3, a4, aa, a5, a6, E, F int32
	var ab, ac, ad, a7, a8, a9, k, ba, bb, bc, ae, bd, be, bf, af, bg int32
	var bh, bi int32
	var bj, ag, bk, bl, ah, ai float64
	r = 0
	aN = m.G0
	b = aN - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO != 6 {
		goto f
	}
	bj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bj) != 87832 {
		goto f
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	z = 32
	U = Fn10049(m, aP, z)
	a = m.M
	i = l + U
	y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	G = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(i))) = G
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = y
	*(*uint8)(unsafe.Add(a, uint32(i)+34)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 32
	ag = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ag
	A = 2
	u = Fn10114(m, e, A)
	a = m.M
	v = l + u
	*(*uint8)(unsafe.Add(a, uint32(v)+32)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = ag
	Fn10056(m, u)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = y
	B = Fn10106(m, e, A)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[81]))
	aQ = Fn10113(m, V+6, u)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aQ)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	aj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	Fn10112(m, B, e, b+64)
	a = m.M
	aR = Fn10113(m, V+7, u)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	ak = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	Fn10112(m, B, 1, b+48)
	a = m.M
	w = Fn10106(m, e, 3)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	Fn10112(m, w, e, b+z)
	a = m.M
	j = l + B
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if aS == e {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aT != 0 {
		goto i
	}
h:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = H
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	Fn10112(m, w, 1, b+16)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aV) < 2 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 < uint32(aW) {
		goto k
	}
j:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
d:
	O = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn10112(m, w, 2, b)
	a = m.M
	ai = base.F64_convert_i32_u(w)
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 432
	return
b:
	Fn10017(m, 42, 54800)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 54848)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10017(m, 42, 54648)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	n = b + 416
	x = b + 272
	aY = m.G0
	c = aY - 48
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if Y == 6 {
		goto n
	}
	if Y != 33 {
		goto o
	}
	ap = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8721(m, c+32, c+16)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	Fn8779(m, n, c)
	a = m.M
g:
	m.G0 = c + 48
	bl = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_eq(bl, float64(0)) != 0 {
		goto m
	}
	o = 0
	p = Fn10106(m, o, 3)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	C = 1
	Fn10112(m, p, C, b+256)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	Fn10112(m, p, 2, b+240)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	D = Fn10114(m, o, C)
	a = m.M
	Z = q + D
	a2 = 72
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(a2)
	ah = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(Z)+8)) = ah
	Fn10056(m, D)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[81]))
	a4 = Fn10113(m, a3+8, D)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(a4)
	aa = Fn10106(m, o, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aa)
	at = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn10112(m, aa, o, b+224)
	a = m.M
	a5 = 7
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	E = Fn10049(m, a6, a5)
	a = m.M
	F = q + E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(F))) = 281474976972800
	ab = E + 16
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto p
	}
	ad = ac
q:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	Q = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(E)
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = av
	Fn9303(m, b+384, b+208, b+192, 132808088)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aA
	Fn9306(m, b+288, b+176, b+160)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	aE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	Fn9894(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	Fn10112(m, p, 0, b+80)
	a = m.M
	k = q + p
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ba) < 2 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bb) < 2 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(q+bc)+8))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	goto b
i:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int64)(unsafe.Add(a, uint32(l+aU)))
	if f == 0 {
		I = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = I
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		W = b + 368
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
k:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = *(*int64)(unsafe.Add(a, uint32(l+aX)+8))
	if g == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		X = b + 368
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*float64)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+base.I32_trunc_sat_f64_u(bk))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(a1)>>4) & 1)
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto g
p:
	ad = ab
	goto q
a:
	return
r:
	if h&4398046511104 == 0 {
		goto s
	}
	ae = b + 288
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	S = aL
t:
	if S != 6 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bd) < 3 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(be) < 3 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int64)(unsafe.Add(a, uint32(q+bf)+16))
	if uint64(t) < 18444492273895866368 {
		goto e
	}
	if t&4398046511104 == 0 {
		goto u
	}
	af = b + 288
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+296)))
	T = aM
v:
	if T != 6 {
		goto e
	}
	ai = ah
	goto l
s:
	S = int64(uint64(h)>>43) & 255
	goto t
u:
	T = int64(uint64(t)>>43) & 255
	goto v
}
func Fn8994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, e, q, V, W, r, f, s, t, u, X, Y, g, v, n int64
	var Z, aa, ab, w, x, y, ac, ad, ae, af, h, z, A, B, ag, ah int64
	var ai, aj, ak, al, am, an, i, C, D, ao, E, ap, aq, F, G, H int64
	var ar, as, at, au, av, aw, ax, ay, I, az, aA, aB, aC int64
	var aD, b, j, J, d, k, aE, aF, K, aG, l, L, aH, aI, N, o int32
	var aJ, aK, aL, aM, O, aN, aO, aP, aQ, P, aR, aS, aT, aU, Q, aV int32
	var aW int32
	var aX, aY, R, S, aZ, T, U float64
	c = 0
	aD = m.G0
	b = aD - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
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
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(aX)
	d = j + J
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < 3 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aE) {
		goto o
	}
n:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	l = k
a:
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	aY = *(*float64)(unsafe.Add(a, uint32(b)+368))
	L = base.I32_trunc_sat_f64_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(L)
	if uint32(l) < 4 {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 < uint32(aH) {
		goto q
	}
p:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
b:
	t = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	o = j + L
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	Fn9207(m, b+336, b+192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aK) < 3 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aL) <= 2 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(j+aM)+16))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	if 1 < uint64(n+-1) {
		goto s
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+368))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto k
	}
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aO) < 5 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aP) <= 4 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+aQ)+32))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
h:
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	Fn8979(m, b+304, b+144, b+128, b+112, b+96)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aS) < 5 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aT) <= 4 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+aU)+32))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	ao = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ao
	if base.I32_wrap_i64(D) != 4 {
		goto v
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn9070(m, b+288, 0, b+48, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
w:
	av = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+368))
	Fn10112(m, base.I32_trunc_sat_f64_u(aZ), 4, b+16)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	I = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(I+-1) {
		goto x
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+304))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
m:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
y:
	m.G0 = b + 400
	return
o:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aF)+16))
	if e == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
		l = k
		goto a
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
		l = k
		goto a
	}
	if e&4398046511104 != 0 {
		K = b + 256
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		aG = *(*int32)(unsafe.Add(a, uint32(d)))
		l = aG
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = k
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aI)+24))
	if f == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
		goto b
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
		goto b
	}
	if f&4398046511104 != 0 {
		N = b + 256
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto b
d:
	return
e:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	goto f
r:
	if g&4398046511104 != 0 {
		O = b + 256
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
k:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	x = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Fn10112(m, J, 0, b+160)
	a = m.M
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto y
s:
	if n == 0 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	aN = Fn10003(m, b+176)
	a = m.M
	if aN == 0 {
		goto l
	}
	goto k
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	goto h
t:
	if h&4398046511104 != 0 {
		P = b + 256
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
i:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = C
	goto j
u:
	if i&4398046511104 != 0 {
		Q = b + 256
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
v:
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn10147(m, b+256, b+80, b+64)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = au
	goto w
x:
	if I == 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aW = Fn10003(m, b)
	a = m.M
	if aW == 0 {
		goto c
	}
	goto m
	goto m
}
func Fn9088(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var bZ, b, b0, b1, b2, Y, Z, aS, aa, H, b3, b4, ab, I, b5, ac int32
	var aT, J, c, u, aU, ad, aV, aW, aX, b6, g, v, b7, b8, b9, ae int32
	var ca, aY, af, K, cb, cc, aZ, cd, ce, cf, cg, a0, a1, ag, L, ch int32
	var ci, a2, a3, cj, h, w, ck, cl, cm, ah, cn, a4, ai, N, co, cp int32
	var a5, cq, cr, cs, ct, x, aj, a6, a7, i, cu, j, y, cv, cw, cx int32
	var ak, cy, O, al, k, cz, cA, cB, cC, cD, am, cE, cF, cG, cH, a8 int32
	var P, an, l, cI, cJ, cK, cL, cM, n, z, cN, cO, cP, ao, cQ, Q int32
	var ap, o, cR, cS, cT, cU, cV, aq, cW, cX, cY, cZ, A, a9, ba, bb int32
	var bc, ar, R, as, bd, be, bf, at, bg, bh, au, av, bi, bj, bk, c0 int32
	var B, aw, ax, bl, bm, bn, bo, C, ay, az, bp, bq, S, br, D, bs int32
	var bt, bu, d, c1, T, c2, aA, bv, aB, c3, bw, aC, c4, aD, p, bx int32
	var by, c5, q, E, c6, c7, c8, aE, c9, bz, aF, U, da, db, bA, dc int32
	var dd, de, df, bB, bC, aG, V, dg, dh, di, bD, dj, r, F, dk, dl int32
	var dm, aH, dn, bE, aI, W, do, dp, bF, dq, dr, ds, dt, X, bG, bH int32
	var bI, du, dv int32
	var aJ, dw, dx, dy, aK, e, bJ, aL, bK, G, bL, s, aM, aN, aO, t float64
	var f float64
	var bM, dz, dA, dB, bN, dC, dD, dE, dF, aP, dG, dH, dI, dJ, aQ, dK int64
	var dL, bO, dM, dN, dO, dP, bP, dQ, dR, dS, dT, bQ, dU, dV, dW, dX int64
	var bR, dY, dZ, bS, bT, d0, bU, bV, bW, aR, d1, d2, bX, d3, d4, d5 int64
	var d6, bY, d7, d8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b8, cd, cg, cl, cq, ct, cw, cE, cH, cO, cW, cZ, c7, dc, df, dl
	_, _ = dq, dt
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	aJ = base.F64_abs(l1)
	if base.F64_lt(aJ, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = l1
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	dz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dB
	Fn9422(m, l0, b+16, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
C:
	m.G0 = b + 96
	return
D:
	Fn10017(m, 45, 6472)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 45, 48576)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bN != 0 {
		goto E
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(dw) != 0 {
		goto i
	}
	e = float64(10)
F:
	bJ = base.F64_mul(e, e)
	if base.F64_le(bJ, float64(4.294967295e+09)) == 0 {
		H = 1
		G = e
		goto G
	}
	aL = bJ
	Z = 1
H:
	aS = Z + 1
	if aS < Z {
		goto I
	}
	aa = aS
J:
	bK = base.F64_mul(e, aL)
	if base.F64_le(bK, float64(4.294967295e+09)) != 0 {
		aL = bK
		Z = aa
		goto H
	}
	H = aa
	G = aL
G:
	if base.F64_ge(l1, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = base.I32_trunc_sat_f64_u(base.F64_add(l1, float64(-2.251799813685248e+15)))
	c = b3
j:
	u = *(*int32)(unsafe.Add(a, uint32(c+J)+4))
	if 33554434 <= u {
		goto D
	}
	if -1 < u {
		ad = u
		goto L
	}
	if base.F64_gt(base.F64_convert_i32_s(u), float64(0)) != 0 {
		goto M
	}
	aU = 0
N:
	ad = aU
L:
	aV = ad << 2
	aW = aV + 8
	if uint32(aW) < 8193 {
		goto O
	}
	aX = 4
	b6 = m.G0
	g = b6 - 32
	m.G0 = g
	v = aW
k:
	b7 = *(*int32)(unsafe.Add(a, _consts[84]))
	if b7 != 0 {
		goto P
	}
	Fn10023(m)
	a = m.M
	goto k
a:
	return
l:
	dx = *(*float64)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = dx
	if aP == 1 {
		Y = b + 64
		goto m
	}
	if base.I32_wrap_i64(aP) != 1 {
		goto Q
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	Y = b + 80
m:
	dy = *(*float64)(unsafe.Add(a, uint32(Y)))
	aK = base.F64_trunc(dy)
	if base.F64_ge(aK, float64(2)) == 0 {
		goto h
	}
	if base.F64_le(aK, float64(36)) == 0 {
		goto h
	}
	e = aK
	goto F
i:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	Fn9062(m, b+80, b+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto l
E:
	if bN != 1 {
		goto i
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	goto l
Q:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn9062(m, b+80, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Y = b + 80
	goto m
I:
	aa = 2147483647
	goto J
K:
	b4 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = base.I64_trunc_sat_f64_u(aJ)
	I = Fn10049(m, b4, 4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = I + b5
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = aQ
	if uint64(aQ) < 4294967296 {
		goto R
	}
	aT = 2
S:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(l1, float64(0))
	if aQ != 0 {
		J = I
		c = ab
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ab+I)+4)) = 0
	J = I
	c = ab
	goto j
R:
	aT = 1
	goto S
M:
	aU = -1
	goto N
c:
	aj = c + x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ad
	bL = float64(1)
	s = base.F64_add(base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_convert_i32_s(u<<5), float64(26))), bL), base.F64_convert_i32_s(H)), bL)
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto n
	}
	i = base.I32_trunc_sat_f64_s(s)
T:
	if uint32(i) < 8193 {
		goto U
	}
	cu = m.G0
	j = cu - 32
	m.G0 = j
	y = i
o:
	cv = *(*int32)(unsafe.Add(a, _consts[84]))
	if cv != 0 {
		goto V
	}
	Fn10023(m)
	a = m.M
	goto o
O:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aV+15)>>3))+uint32(_consts[85]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[50]))))
	ag = a0 * 12
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[51])))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[52])))
	if uint32(ch) <= uint32(L) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[51]))) = L + a1
	ci = *(*int32)(unsafe.Add(a, _consts[53]))
	a2 = 4
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(L)>>(uint(a2)%32))))) = uint8(a2)
	x = L
	goto c
X:
	x = aZ
	goto c
Y:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ce
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	dN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(dN) >> 20)
	cf = *(*int32)(unsafe.Add(a, _consts[88]))
	cg = Fn9991(m, cf, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = g + 32
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51]))) = K + aY
	cc = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(K)>>4)))) = uint8(aX)
	aZ = K
	goto p
P:
	b8 = 0
	dK = *(*int64)(unsafe.Add(a, _consts[89]))
	dL = *(*int64)(unsafe.Add(a, _consts[90]))
	bO = dK + dL
	dM = Fn10050(m)
	a = m.M
	if bO < dM {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bO)
	a = m.M
aa:
	if !(uint32(v) < 8193) {
		b9 = Fn10052(m, v, aX)
		a = m.M
		aZ = b9
		goto p
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[85]))))
	ca = Fn10048(m, ae)
	a = m.M
	if ca == 0 {
		goto Y
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[50]))))
	af = ae * 12
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	cb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	if uint32(cb) <= uint32(K) {
		v = aY
		goto k
	}
	goto Z
W:
	a3 = 4
	cj = m.G0
	h = cj - 32
	m.G0 = h
	w = a1
q:
	ck = *(*int32)(unsafe.Add(a, _consts[84]))
	if ck != 0 {
		goto ab
	}
	Fn10023(m)
	a = m.M
	goto q
ac:
	x = a5
	goto c
ad:
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = cr
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	dR = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(dR) >> 20)
	cs = *(*int32)(unsafe.Add(a, _consts[88]))
	ct = Fn9991(m, cs, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51]))) = N + a4
	cp = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(N)>>4)))) = uint8(a3)
	a5 = N
	goto r
ab:
	cl = 0
	dO = *(*int64)(unsafe.Add(a, _consts[89]))
	dP = *(*int64)(unsafe.Add(a, _consts[90]))
	bP = dO + dP
	dQ = Fn10050(m)
	a = m.M
	if bP < dQ {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bP)
	a = m.M
af:
	if !(uint32(w) < 8193) {
		cm = Fn10052(m, w, a3)
		a = m.M
		a5 = cm
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[85]))))
	cn = Fn10048(m, ah)
	a = m.M
	if cn == 0 {
		goto ad
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[50]))))
	ai = ah * 12
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51])))
	co = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[52])))
	if uint32(co) <= uint32(N) {
		w = a4
		goto q
	}
	goto ae
n:
	if base.F64_lt(s, float64(0)) != 0 {
		goto ag
	}
	a6 = 2147483647
ah:
	if base.F64_ne(s, s) != 0 {
		goto ai
	}
	a7 = a6
aj:
	i = a7
	goto T
ag:
	a6 = -2147483648
	goto ah
ai:
	a7 = 0
	goto aj
b:
	a9 = c + 4
	ba = a9 + x
	bb = 2147483647
	if uint32(A) < uint32(bb) {
		goto ak
	}
	bc = bb
al:
	ar = c + bc
	R = i
	as = J
am:
	if base.F64_gt(G, float64(-1))&base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		be = base.I32_trunc_sat_f64_u(G)
		goto an
	}
	if base.F64_gt(G, float64(0)) != 0 {
		goto ao
	}
	bd = 0
ap:
	be = bd
an:
	bf = c + as
	at = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = at + 1
	if uint32(bg) < 2 {
		aM = float64(0)
		B = at
		goto aq
	}
	bh = at << 2
	bS = base.I64_extend_i32_u(be)
	bT = 0
	au = a9 + (as + bh)
	av = ba + bh
	bi = bg
ar:
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	bU = bT<<32 | d0
	bV = base.I64_div_u_s(bU, bS)
	*(*uint32)(unsafe.Add(a, uint32(av))) = uint32(bV)
	bW = bU - bV*bS
	bj = -4
	bk = bi + -1
	if 1 < uint32(bk) {
		bT = bW
		au = au + bj
		av = av + bj
		bi = bk
		goto ar
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aM = base.F64_convert_i64_u(bW)
	B = c0
aq:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = B
	if B != 0 {
		goto as
	}
	C = 1
s:
	if H < 1 {
		d = R
		goto d
	}
	if C&base.F64_eq(aM, float64(0)) != 0 {
		d = R
		goto d
	}
	ay = R
	aN = aM
	az = 1
at:
	aO = base.F64_floor(base.F64_div(aN, e))
	t = base.F64_sub(aN, base.F64_mul(aO, e))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto t
	}
	S = base.I32_trunc_sat_f64_s(t)
au:
	br = -2147483648
	if ay == br {
		goto av
	}
	D = ay + -1
aw:
	if S < 10 {
		goto ax
	}
	f = base.F64_convert_i32_u(S + 87)
ay:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto u
	}
	bu = base.I32_trunc_sat_f64_s(f)
az:
	*(*uint8)(unsafe.Add(a, uint32(ar+D))) = uint8(bu)
	if H <= az {
		d = D
		goto d
	}
	if C&base.F64_eq(aO, float64(0)) == 0 {
		ay = D
		aN = aO
		az = az + 1
		goto at
	}
	d = D
d:
	if C == 0 {
		R = d
		as = x
		goto am
	}
	if base.F64_ge(l1, float64(2.251799813685248e+15)) == 0 {
		goto aA
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(l1, float64(-2.251799813685248e+15)))
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+aB)))
	if c3 == 0 {
		aD = d
		goto aB
	}
	bw = -2147483648
	if d == bw {
		goto aC
	}
	aC = d + -1
aD:
	c4 = 45
	*(*uint8)(unsafe.Add(a, uint32(ar+aC))) = uint8(c4)
	aD = aC
aB:
	p = i - aD
	bx = p + 4
	if uint32(bx) < 8193 {
		goto aE
	}
	by = 195
	c5 = m.G0
	q = c5 - 32
	m.G0 = q
	E = bx
w:
	c6 = *(*int32)(unsafe.Add(a, _consts[84]))
	if c6 != 0 {
		goto aF
	}
	Fn10023(m)
	a = m.M
	goto w
U:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[85]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[50]))))
	an = a8 * 12
	l = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	if uint32(cI) <= uint32(l) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[51]))) = l + P
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[53]))
	cL = 254
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(l)>>4)))) = uint8(cL)
	if P == cJ {
		A = l
		goto b
	}
	base.MemoryFill(m, c+l, int32(0), P)
	A = l
	goto b
aH:
	A = am
	goto b
aI:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	dV = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(dV) >> 20)
	cG = *(*int32)(unsafe.Add(a, _consts[88]))
	cH = Fn9991(m, cG, 33555012, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = j + 32
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[51]))) = k + O
	cA = *(*int32)(unsafe.Add(a, _consts[53]))
	cB = -2
	*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(k)>>4)))) = uint8(cB)
	if O == 0 {
		am = k
		goto e
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cD+k, cC, O)
	am = k
	goto e
V:
	cw = 0
	dS = *(*int64)(unsafe.Add(a, _consts[89]))
	dT = *(*int64)(unsafe.Add(a, _consts[90]))
	bQ = dS + dT
	dU = Fn10050(m)
	a = m.M
	if bQ < dU {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bQ)
	a = m.M
aK:
	if !(uint32(y) < 8193) {
		cx = Fn10052(m, y, 0)
		a = m.M
		am = cx
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[85]))))
	cy = Fn10048(m, ak)
	a = m.M
	if cy == 0 {
		goto aI
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[50]))))
	al = ak * 12
	k = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[51])))
	cz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	if uint32(cz) <= uint32(k) {
		y = O
		goto o
	}
	goto aJ
aG:
	cM = m.G0
	n = cM - 32
	m.G0 = n
	z = P
x:
	cN = *(*int32)(unsafe.Add(a, _consts[84]))
	if cN != 0 {
		goto aL
	}
	Fn10023(m)
	a = m.M
	goto x
aM:
	A = aq
	goto b
aN:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = cX
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	dZ = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(dZ) >> 20)
	cY = *(*int32)(unsafe.Add(a, _consts[88]))
	cZ = Fn9991(m, cY, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = n + 32
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51]))) = o + Q
	cS = *(*int32)(unsafe.Add(a, _consts[53]))
	cT = -2
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(o)>>4)))) = uint8(cT)
	if Q == 0 {
		aq = o
		goto f
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, cV+o, cU, Q)
	aq = o
	goto f
aL:
	cO = 0
	dW = *(*int64)(unsafe.Add(a, _consts[89]))
	dX = *(*int64)(unsafe.Add(a, _consts[90]))
	bR = dW + dX
	dY = Fn10050(m)
	a = m.M
	if bR < dY {
		goto aP
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bR)
	a = m.M
aP:
	if !(uint32(z) < 8193) {
		cP = Fn10052(m, z, 0)
		a = m.M
		aq = cP
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[85]))))
	cQ = Fn10048(m, ao)
	a = m.M
	if cQ == 0 {
		goto aN
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[50]))))
	ap = ao * 12
	o = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[51])))
	cR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52])))
	if uint32(cR) <= uint32(o) {
		z = Q
		goto x
	}
	goto aO
ak:
	bc = A
	goto al
ao:
	bd = -1
	goto ap
as:
	aw = B + -1
	ax = ba + B<<2
aQ:
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	bm = base.B2i32(bl == 0)
	if bl != 0 {
		C = bm
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aw
	bn = -1
	bo = aw + bn
	if bo != bn {
		aw = bo
		ax = ax + -4
		goto aQ
	}
	C = bm
	goto s
t:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aR
	}
	bp = 2147483647
aS:
	if base.F64_ne(t, t) != 0 {
		goto aT
	}
	bq = bp
aU:
	S = bq
	goto au
aR:
	bp = -2147483648
	goto aS
aT:
	bq = 0
	goto aU
av:
	D = br
	goto aw
u:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aV
	}
	bs = 2147483647
aW:
	if base.F64_ne(f, f) != 0 {
		goto aX
	}
	bt = bs
aY:
	bu = bt
	goto az
ax:
	f = base.F64_convert_i32_s(S + 48)
	goto ay
aV:
	bs = -2147483648
	goto aW
aX:
	bt = 0
	goto aY
aA:
	aR = base.I64_trunc_sat_f64_u(aJ)
	c1 = 0
	T = Fn10049(m, c1, 4)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = T + c2
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = aR
	if uint64(aR) < 4294967296 {
		goto aZ
	}
	bv = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(l1, float64(0))
	if aR != 0 {
		aB = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+T)+4)) = 0
	aB = T
	goto v
aZ:
	bv = 1
	goto a0
aC:
	aC = bw
	goto aD
g:
	bG = c + X
	bH = 0
	if bH < p {
		goto a1
	}
	bI = bH
a2:
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI
	if p == 0 {
		goto a3
	}
	base.MemoryCopy(m, bG+4, ar+aD, p)
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(X)
	goto C
aE:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+11)>>3))+uint32(_consts[85]))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[50]))))
	aG = bB * 12
	V = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[51])))
	dg = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
	if uint32(dg) <= uint32(V) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[51]))) = V + bC
	dh = *(*int32)(unsafe.Add(a, _consts[53]))
	di = 195
	*(*uint8)(unsafe.Add(a, uint32(dh+int32(uint32(V)>>4)))) = uint8(di)
	X = V
	goto g
a5:
	X = bA
	goto g
a6:
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = dd
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	d4 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(d4) >> 20)
	de = *(*int32)(unsafe.Add(a, _consts[88]))
	df = Fn9991(m, de, 33555012, q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = q + 32
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[51]))) = U + bz
	db = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(U)>>4)))) = uint8(by)
	bA = U
	goto y
aF:
	c7 = 0
	d1 = *(*int64)(unsafe.Add(a, _consts[89]))
	d2 = *(*int64)(unsafe.Add(a, _consts[90]))
	bX = d1 + d2
	d3 = Fn10050(m)
	a = m.M
	if bX < d3 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bX)
	a = m.M
a8:
	if !(uint32(E) < 8193) {
		c8 = Fn10052(m, E, by)
		a = m.M
		bA = c8
		goto y
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[85]))))
	c9 = Fn10048(m, aE)
	a = m.M
	if c9 == 0 {
		goto a6
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[50]))))
	aF = aE * 12
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[51])))
	da = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[52])))
	if uint32(da) <= uint32(U) {
		E = bz
		goto w
	}
	goto a7
a4:
	bD = 195
	dj = m.G0
	r = dj - 32
	m.G0 = r
	F = bC
z:
	dk = *(*int32)(unsafe.Add(a, _consts[84]))
	if dk != 0 {
		goto a9
	}
	Fn10023(m)
	a = m.M
	goto z
ba:
	X = bF
	goto g
bb:
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = dr
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	d8 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(d8) >> 20)
	ds = *(*int32)(unsafe.Add(a, _consts[88]))
	dt = Fn9991(m, ds, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = r + 32
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[51]))) = W + bE
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(W)>>4)))) = uint8(bD)
	bF = W
	goto A
a9:
	dl = 0
	d5 = *(*int64)(unsafe.Add(a, _consts[89]))
	d6 = *(*int64)(unsafe.Add(a, _consts[90]))
	bY = d5 + d6
	d7 = Fn10050(m)
	a = m.M
	if bY < d7 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, _consts[89])) = 0
	Fn10051(m, bY)
	a = m.M
bd:
	if !(uint32(F) < 8193) {
		dm = Fn10052(m, F, bD)
		a = m.M
		bF = dm
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[85]))))
	dn = Fn10048(m, aH)
	a = m.M
	if dn == 0 {
		goto bb
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[50]))))
	aI = aH * 12
	W = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[51])))
	do = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[52])))
	if uint32(do) <= uint32(W) {
		F = bE
		goto z
	}
	goto bc
a1:
	bI = p
	goto a2
}
func Fn9213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ba, bb, b, k, N, ac, ad, bc, ae, E, bd, F, G, af, w, ag int32
	var ah, x, O, be, P, Q, bf, ai, d, aj, ak, i, al, y, z, v int32
	var c, e, g, A, R, bg, bh, am, an, ao, ap, aq, l, S, ar, bi int32
	var bj, bk, as, bl, bm, at, au, f, av, n, aw, B, T, bn, bo, ax int32
	var ay, az, aA, aB, h, bp, bq, br, aC, aD, aE, aF, H, U, bs, bt int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, bu, bv, bw, C, aP, I, aQ int32
	var V, W, bx, by, aR, X, J, aS, aT, Y, aU, aV, bz, aW, aX, bA int32
	var bB, aY, bC, bD, bE, Z, o, p, bF, aa, ab, aZ, a0, a1, bG, bH int32
	var D, bI, bJ, bK, a2, a3, a4, a5, bL, bM, a6, a7, a8, bN, bO, bP int64
	var bQ, K, bR, L, j, bS, q, r, s, t, u, a9 float64
	ba = 0
	bb = m.G0
	b = bb - 208
	m.G0 = b
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = base.I32_trunc_sat_f64_u(bQ)
	ac = *(*int32)(unsafe.Add(a, uint32(k+N)))
	if ac != -1 {
		d = ac
		goto x
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	ad = b + 96
	K = float64(0)
	bc = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(ad)))
	E = ae + base.I32_trunc_sat_f64_u(bR)
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = *(*int32)(unsafe.Add(a, uint32(ae+(bd-F)+-4)))
	if G < bc {
		j = K
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < af {
		Q = af
		goto i
	}
	bK = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	w = base.I32_wrap_i64(bK)
	if 83 <= w {
		goto y
	}
	x = 1
e:
	O = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if -1 < O {
		goto z
	}
	if G < F {
		j = K
		goto d
	}
	L = base.F64_floor(base.F64_div(base.F64_convert_i32_s(G-F), base.F64_convert_i32_u(x)))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto j
	}
	P = base.I32_trunc_sat_f64_s(L)
A:
	if P < 0 {
		j = K
		goto d
	}
	Q = P
i:
	j = base.F64_convert_i32_u(Q)
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ai = base.I32_trunc_sat_f64_s(j)
B:
	d = ai
x:
	if l5 < 1 {
		o = ba
		p = 0
		goto b
	}
	aj = 2147483647
	if uint32(N) < uint32(aj) {
		goto C
	}
	ak = aj
D:
	i = k + ak
	al = i + 4
	bS = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = 0
	z = y
	v = y
	c = y
	e = y
	g = y
E:
	if d <= z {
		l = z
		goto f
	}
	A = z
	R = al + z<<1
F:
	if D != 67 {
		goto G
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	q = base.F64_convert_i32_u(bg)
H:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto l
	}
	ao = base.I32_trunc_sat_f64_s(q)
I:
	ap = ao + -9
	if 23 < uint32(ap) {
		l = A
		goto f
	}
	if int32(1)<<(uint(ap)%32)&8388635 == 0 {
		l = A
		goto f
	}
	aq = A + 1
	if d != aq {
		A = aq
		R = R + 2
		goto F
	}
J:
	if e < 1 {
		Z = c
		goto m
	}
	if l3 == 2 {
		o = v
		p = c
		goto b
	}
	if l3 == 1 {
		goto n
	}
	if e == 1 {
		goto n
	}
	S = k + c + l4
	ar = 2
	if e != ar {
		goto K
	}
	bi = int32(uint32(g) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(S)+4)) = uint8(bi)
	as = 1
L:
	Z = as + c
m:
	o = d
	p = Z
b:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	aa = Fn10049(m, bF, 7)
	a = m.M
	ab = k + aa
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 281474976841728
	aZ = aa + 16
	a0 = 2147483647
	if uint32(aZ) < uint32(a0) {
		goto M
	}
	a1 = a0
N:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a1
	a9 = base.F64_convert_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = a9
	a2 = 4679492350756519936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(o)
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	bL = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	bM = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	Fn9183(m, b+144, b+80, b+64, b+48, -1166129818)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(p)
	a6 = 4679492900512333824
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	bN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	Fn9183(m, b+144, b+32, b+16, b, -1825465773)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = a9
	m.G0 = b + 208
	return
y:
	if !(85 <= uint32(w)) {
		x = 2
		goto e
	}
	if !(87 <= uint32(w)) {
		x = 4
		goto e
	}
	if w == 90 {
		goto O
	}
	ag = 8
P:
	if w == 89 {
		goto Q
	}
	ah = ag
R:
	x = ah
	goto e
O:
	ag = 4
	goto P
Q:
	ah = 2
	goto R
j:
	be = Fn10005(m, L)
	a = m.M
	P = be
	goto A
z:
	if O*x+F <= G {
		Q = O
		goto i
	}
	j = K
	goto d
k:
	bf = Fn10005(m, j)
	a = m.M
	ai = bf
	goto B
C:
	ak = N
	goto D
S:
	Fn10017(m, 44, 69112)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 44, 69112)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 44, 69144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aU = c + l4
	if e != 2 {
		goto V
	}
	aV = 1
	if l3 != aV {
		goto W
	}
	if g&15 != 0 {
		goto T
	}
W:
	bz = int32(uint32(g) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(k+aU)+4)) = uint8(bz)
	aY = aV
X:
	Z = aY + c
	goto m
g:
	if Y < d {
		goto U
	}
	goto o
p:
	Y = h
	goto g
c:
	aP = l5 - c
	if base.B2i32(aP == 1)&base.B2i32(e == 2) != 0 {
		o = v
		p = c
		goto b
	}
	if base.B2i32(aP == 2)&base.B2i32(e == 3) != 0 {
		o = v
		p = c
		goto b
	}
	I = C | g<<6
	aQ = e + 1
	if aQ < e {
		goto Y
	}
	V = aQ
Z:
	if V != 4 {
		X = v
		J = c
		aS = V
		aT = I
		goto aa
	}
	W = k + l4 + c
	*(*uint8)(unsafe.Add(a, uint32(W)+6)) = uint8(I)
	bx = int32(uint32(I) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(W)+5)) = uint8(bx)
	by = int32(uint32(I) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(W)+4)) = uint8(by)
	aR = 0
	X = n
	J = c + 3
	aS = aR
	aT = aR
aa:
	if J < l5 {
		z = n
		v = X
		c = J
		e = aS
		g = aT
		goto E
	}
	o = X
	p = J
	goto b
q:
	C = 62
	goto c
ab:
	Fn10017(m, 44, 69176)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 44, 69144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 44, 69080)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if D != 67 {
		goto ae
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(i+l<<1)+4)))
	r = base.F64_convert_i32_u(bl)
af:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto r
	}
	f = base.I32_trunc_sat_f64_s(r)
ag:
	av = l + 1
	if av < l {
		goto ah
	}
	n = av
ai:
	if f != 61 {
		goto aj
	}
	if e <= 1 {
		goto ac
	}
	if d <= n {
		h = n
		goto h
	}
	aw = i + 4
	B = n
	T = aw + n<<1
ak:
	if D != 67 {
		goto al
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	s = base.F64_convert_i32_u(bn)
am:
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto s
	}
	az = base.I32_trunc_sat_f64_s(s)
an:
	aA = az + -9
	if 23 < uint32(aA) {
		h = B
		goto h
	}
	if int32(1)<<(uint(aA)%32)&8388635 == 0 {
		h = B
		goto h
	}
	aB = B + 1
	if d != aB {
		B = aB
		T = T + 2
		goto ak
	}
	h = d
h:
	if e != 2 {
		goto p
	}
	if h != d {
		goto ao
	}
	if l3 == 2 {
		o = v
		p = c
		goto b
	}
	Fn10017(m, 44, 69144)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l != d {
		goto ad
	}
	goto J
G:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al+A))))
	q = base.F64_convert_i32_u(bh)
	goto H
l:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ap
	}
	am = 2147483647
aq:
	if base.F64_ne(q, q) != 0 {
		goto ar
	}
	an = am
as:
	ao = an
	goto I
ap:
	am = -2147483648
	goto aq
ar:
	an = 0
	goto as
K:
	bj = int32(uint32(g) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(S)+5)) = uint8(bj)
	bk = int32(uint32(g) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(S)+4)) = uint8(bk)
	as = ar
	goto L
ae:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i+l)+4)))
	r = base.F64_convert_i32_u(bm)
	goto af
r:
	if base.F64_lt(r, float64(0)) != 0 {
		goto at
	}
	at = 2147483647
au:
	if base.F64_ne(r, r) != 0 {
		goto av
	}
	au = at
aw:
	f = au
	goto ag
at:
	at = -2147483648
	goto au
av:
	au = 0
	goto aw
ah:
	n = 2147483647
	goto ai
aj:
	aL = f + -65
	if uint32(aL) < 26 {
		C = aL
		goto c
	}
	if 25 < uint32(f+-97) {
		goto ax
	}
	C = f + -71
	goto c
al:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw+B))))
	s = base.F64_convert_i32_u(bo)
	goto am
s:
	if base.F64_lt(s, float64(0)) != 0 {
		goto ay
	}
	ax = 2147483647
az:
	if base.F64_ne(s, s) != 0 {
		goto aA
	}
	ay = ax
aB:
	az = ay
	goto an
ay:
	ax = -2147483648
	goto az
aA:
	ay = 0
	goto aB
ao:
	if D != 67 {
		goto aC
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(i+h<<1)+4)))
	t = base.F64_convert_i32_u(bq)
aD:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aE = base.I32_trunc_sat_f64_s(t)
aE:
	if aE != 61 {
		goto p
	}
	aF = h + 1
	if d <= aF {
		Y = aF
		goto g
	}
	H = h
	U = i + h<<1 + 6
aF:
	if D != 67 {
		goto aG
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	u = base.F64_convert_i32_u(bs)
aH:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aI = base.I32_trunc_sat_f64_s(u)
aI:
	aJ = aI + -9
	if 23 < uint32(aJ) {
		goto v
	}
	if int32(1)<<(uint(aJ)%32)&8388635 == 0 {
		goto v
	}
	aK = H + 1
	if d+-1 != aK {
		H = aK
		U = U + 2
		goto aF
	}
	goto o
a:
	return
aC:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i+h)+4)))
	t = base.F64_convert_i32_u(br)
	goto aD
t:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aJ
	}
	aC = 2147483647
aK:
	if base.F64_ne(t, t) != 0 {
		goto aL
	}
	aD = aC
aM:
	aE = aD
	goto aE
aJ:
	aC = -2147483648
	goto aK
aL:
	aD = 0
	goto aM
aN:
	Y = H + 1
	goto g
aG:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i+5+H))))
	u = base.F64_convert_i32_u(bt)
	goto aH
u:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aO
	}
	aG = 2147483647
aP:
	if base.F64_ne(u, u) != 0 {
		goto aQ
	}
	aH = aG
aR:
	aI = aH
	goto aI
aO:
	aG = -2147483648
	goto aP
aQ:
	aH = 0
	goto aR
v:
	goto aN
ax:
	if !(9 < uint32(f+-48)) {
		C = f + 4
		goto c
	}
	if base.F64_eq(bS, float64(0)) != 0 {
		goto aS
	}
	if f != 45 {
		goto aT
	}
	goto q
w:
	if aO == 64 {
		goto ab
	}
	C = 63
	goto c
aT:
	if f == 95 {
		goto aU
	}
	aN = 64
aV:
	aO = aN
	goto w
aS:
	if f == 43 {
		goto q
	}
	if f == 47 {
		goto aW
	}
	aM = 64
aX:
	aO = aM
	goto w
aW:
	aM = 63
	goto aX
aU:
	aN = 63
	goto aV
Y:
	V = 2147483647
	goto Z
V:
	if l3 != 1 {
		goto aY
	}
	if g&3 != 0 {
		goto S
	}
aY:
	aW = 2
	aX = k + aU
	bA = int32(uint32(g) >> (uint(aW) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aX)+5)) = uint8(bA)
	bB = int32(uint32(g) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(aX)+4)) = uint8(bB)
	aY = aW
	goto X
M:
	a1 = aZ
	goto N
}
func Fn9241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cf, b, e, c, f, z, cg, T, q, ay, az, aA, aB, A, aC, ch int32
	var ci, aD, aE, r, U, cj, aF, ck, aG, aH, cl, aI, B, cm, V, W int32
	var C, aJ, aK, cn, D, X, E, co, aL, s, aM, aN, cp, aO, aP, cq int32
	var aQ, Y, cr, cs, aR, Z, aS, aT, t, aU, ct, cu, aa, ab, ac, cv int32
	var aV, cw, k, cx, aW, aX, aY, cy, cz, cA, F, ad, cB, cC, aZ, a0 int32
	var a1, a2, a3, a4, l, cD, ae, af, cE, a5, n, ag, a6, a7, G, H int32
	var ah, cF, a8, I, ai, o, cG, cH, cI, cJ, cK, u, a9, J, aj, cL int32
	var ba, bb, bc, bd, cM, ak, be, bf, bg, bh, bi, bj, bk, cN, bl, bm int32
	var bn, al, cO, K, bo, cP, bp, bq, cQ, br, g, cR, am, bs, cS, v int32
	var bt, cT, bu, cU, cV, w, L, j, an, bv, cW, cX, cY, cZ, c0, c1 int32
	var bw, c2, ao, bx, ap, N, O, c3, by, c4, bz, c5, c6, bA, c7, bB int32
	var bC, c8, bD, bE, c9, da, db, bF, bG, dc, bH, bI, bJ, dd, bK, bL int32
	var de, bM, bN, df, dg, dh, bO, di, dj, aq, dk, dl, dm, ar, dn, do int32
	var bP, dp, dq, dr, bQ, ds, as, d, bR, at, dt, au, du, P, bS, Q int32
	var bT, dv, bU, bV, av, R, dw, dx, dy, S, dz, aw, bW, dA, dB, dC int32
	var dD, bX, bY, dE, bZ, b0, dF, dG, dH, b1, dI, dJ, dK, dL int32
	var b2, h, b3, dM, dN, dO, dP, b4, b5, dQ, dR, b6, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, b7, ax, d0, d1, d2, d3, x, b8, d4, d5, b9, d6 int64
	var ca, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var cb, i, ej, y, p, ek, cc, cd, el, em, ce float64
	_ = cX
	cf = m.G0
	b = cf - 288
	m.G0 = b
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(b2) != 7 {
		goto g
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(cb)
	if e == 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + e
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if z != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = cb
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	T = cg * 20
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = T + q
	if base.I32_wrap_i64(h) != 5 {
		goto t
	}
	if T < 1 {
		goto a
	}
	az = base.I32_trunc_sat_f64_u(i)
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto u
	}
	aB = aA
v:
	A = q
w:
	aC = c + A
	ch = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if ch != aB {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aC+18))))
	if ci&255 == 5 {
		k = A
		goto d
	}
x:
	aD = A + 20
	if aD < ay {
		A = aD
		goto w
	}
a:
	g = 0
b:
	if g == 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, _consts[12]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if am != 0 {
		goto y
	}
	bs = f + 12
z:
	cS = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = g + -1
	if am != 0 {
		goto A
	}
	bt = 20
B:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c+cS+v*bt+16))))
	if cT&9 != 8 {
		goto g
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dV
	bu = b + 272
	cU = 0
	cV = m.G0
	w = cV - 16
	m.G0 = w
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = *(*float64)(unsafe.Add(a, uint32(b)))
	j = base.I32_trunc_sat_f64_u(ek)
	an = L + j
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if bv == cU {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if cW&16 == 0 {
		goto C
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = cY + 1
C:
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[12]))
	c1 = *(*int32)(unsafe.Add(a, uint32(L+c0+bv*24)+8))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	dW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dX
	c2 = Fn9161(m, w)
	a = m.M
	if bw == cZ {
		goto D
	}
	ao = c1
	bx = bw
	ap = c2
E:
	N = L + ap
	O = L + ao
	c3 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	by = 12
	c4 = *(*int32)(unsafe.Add(a, uint32(O+by)))
	*(*int32)(unsafe.Add(a, uint32(N+4))) = c4
	bz = 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(O+bz))))
	*(*uint8)(unsafe.Add(a, uint32(N+bz))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	*(*uint8)(unsafe.Add(a, uint32(N+18))) = uint8(c6)
	bA = bx + -1
	if bA != 0 {
		ao = ao + by
		bx = bA
		ap = ap + 20
		goto E
	}
D:
	if j == 0 {
		goto e
	}
	c7 = 0
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	if bB == c7 {
		goto e
	}
	bC = int32(uint32(j) >> 4)
	if uint32(j) < uint32(bB) {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[92]))
	bD = int32(uint32(j) >> 5)
	bE = c8 + bD&134217472 + bD&224
	dY = *(*int64)(unsafe.Add(a, uint32(bE)))
	dZ = *(*int64)(unsafe.Add(a, uint32(bE)+16))
	if dY&(int64(1)<<(uint(base.I64_extend_i32_u(bC))%64))&(dZ^-1) == 0 {
		goto G
	}
F:
	c9 = *(*int32)(unsafe.Add(a, _consts[93]))
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(c9+int32(uint32(j)>>9)))) = uint8(da)
G:
	db = *(*int32)(unsafe.Add(a, _consts[53]))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(db+bC))))
	if bF == 7 {
		goto e
	}
	if bF == 246 {
		goto e
	}
	Fn10053(m, j, 7)
	a = m.M
e:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(bu))) = b7
	m.G0 = w + 16
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if dc != 0 {
		goto H
	}
	bH = c + bG + v*20
	*(*uint8)(unsafe.Add(a, uint32(bH)+17)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(bH)+8)) = cc
I:
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto c
	}
	dd = 0
	bK = *(*int32)(unsafe.Add(a, _consts[84]))
	if bK == dd {
		goto c
	}
	bL = int32(uint32(e) >> 4)
	if uint32(e) < uint32(bK) {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, _consts[92]))
	bM = int32(uint32(e) >> 5)
	bN = de + bM&134217472 + bM&224
	d0 = *(*int64)(unsafe.Add(a, uint32(bN)))
	d1 = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if d0&(int64(1)<<(uint(base.I64_extend_i32_u(bL))%64))&(d1^-1) == 0 {
		goto K
	}
J:
	df = *(*int32)(unsafe.Add(a, _consts[93]))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(e)>>9)))) = uint8(dg)
K:
	dh = *(*int32)(unsafe.Add(a, _consts[53]))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dh+bL))))
	if bO == 7 {
		goto c
	}
	if bO == 246 {
		goto c
	}
	di = 7
	dj = *(*int32)(unsafe.Add(a, _consts[94]))
	aq = int32(uint32(e) >> 13)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj+aq))))
	switch dk + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
c:
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
i:
	m.G0 = b + 288
	return
g:
	cd = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(x) != 58 {
		ca = x
		ce = cd
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	bQ = b + 272
	ds = m.G0
	as = ds - 16
	m.G0 = as
	el = *(*float64)(unsafe.Add(a, uint32(b+112)))
	d = base.I32_trunc_sat_f64_u(el)
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = d
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	at = bR + d
	dt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bR+dt)+8))
	du = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if du != 0 {
		goto f
	}
	if au != 0 {
		goto O
	}
	P = 195
P:
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	Q = bS << (uint(au) % 32)
	bT = int32(int64(Q) + int64(int32(4)))
	if uint32(bT) < 8193 {
		goto Q
	}
	dv = Fn10019(m, bT, P)
	a = m.M
	S = dv
j:
	dz = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = aw + S
	*(*int32)(unsafe.Add(a, uint32(bW))) = bS
	if Q == dz {
		goto R
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aw+d)+4))
	base.MemoryCopy(m, bW+4, aw+dA+12, Q)
R:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(dC+d)+8)) = S
	if d == dB {
		goto f
	}
	dD = 0
	bX = *(*int32)(unsafe.Add(a, _consts[84]))
	if bX == dD {
		goto f
	}
	bY = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bX) {
		goto S
	}
	dE = *(*int32)(unsafe.Add(a, _consts[92]))
	bZ = int32(uint32(d) >> 5)
	b0 = dE + bZ&134217472 + bZ&224
	d4 = *(*int64)(unsafe.Add(a, uint32(b0)))
	d5 = *(*int64)(unsafe.Add(a, uint32(b0)+16))
	if d4&(int64(1)<<(uint(base.I64_extend_i32_u(bY))%64))&(d5^-1) == 0 {
		goto T
	}
S:
	dF = *(*int32)(unsafe.Add(a, _consts[93]))
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(d)>>9)))) = uint8(dG)
T:
	dH = *(*int32)(unsafe.Add(a, _consts[53]))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH+bY))))
	if b1 == 58 {
		goto f
	}
	if b1 == 246 {
		goto f
	}
	Fn10053(m, d, 58)
	a = m.M
f:
	if au != 0 {
		goto U
	}
	b9 = 195
V:
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = b9
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+d)+8))
	*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_convert_i32_u(dJ)
	m.G0 = as + 16
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	em = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ca = d6
	ce = em
N:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ca
	*(*float64)(unsafe.Add(a, uint32(l4))) = ce
	if l5 == 0 {
		goto W
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	Fn9183(m, l0, b+96, b+80, b+64, l3)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto X
	}
	goto i
s:
	if base.I32_wrap_i64(h) != 5 {
		goto Y
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aY == 0 {
		goto a
	}
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[12]))
	cA = *(*int32)(unsafe.Add(a, uint32(c+cz+z*24)+8))
	F = cA + c + 17
	ad = cy
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(F+-5)))
	if cB != base.I32_trunc_sat_f64_u(i) {
		goto aa
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cC&255 == 5 {
		goto ab
	}
aa:
	aZ = ad + 1
	if aY == aZ {
		goto a
	}
	F = F + 12
	ad = aZ
	goto Z
d:
	if k == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-cx), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_s(p)
	goto b
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aE&8 != 0 {
		goto ac
	}
	if T < 1 {
		goto a
	}
	r = q
ad:
	U = c + r
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	if cj != l3 {
		goto ae
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if aF == base.I32_trunc_sat_f64_u(i) {
		k = r
		goto d
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(U+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	dM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	ck = Fn10130(m, b+144, b+128)
	a = m.M
	if ck != 0 {
		k = r
		goto d
	}
ae:
	aG = r + 20
	if aG < ay {
		r = aG
		goto ad
	}
	goto a
u:
	aB = az
	goto v
ac:
	if aE&32 == 0 {
		goto af
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	aH = b + 272
	cl = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = *(*float64)(unsafe.Add(a, uint32(b+192)))
	B = aI + base.I32_trunc_sat_f64_u(ej)
	cm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	V = aI + cm
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+19)))
	C = W & 31
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = int32(1) << (uint(W) % 32)
	if aK < 16 {
		D = cl
		goto l
	}
	if 15 < uint32(C) {
		goto ag
	}
	y = base.F64_convert_i32_u(int32(5) << (uint(C) % 32))
ah:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto m
	}
	D = base.I32_trunc_sat_f64_s(y)
l:
	X = int32(int64(V) + int64(int32(20)<<(uint(W)%32)))
	if D == 0 {
		goto ai
	}
	base.MemoryFill(m, X, int32(0), D)
ai:
	if aJ < 1 {
		goto aj
	}
	E = 0
ak:
	co = *(*int32)(unsafe.Add(a, uint32(V+E*20)))
	aL = co
al:
	s = aL & int32(int64(int32(2)<<(uint(C)%32))+int64(int32(-1)))
	if aK < 32769 {
		goto am
	}
	aM = 2
	aN = X + int32(uint32(s)>>(uint(aM)%32))*20 + s<<(uint(aM)%32)&12
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cp != 0 {
		goto n
	}
	aO = E + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	Y = aO
an:
	if Y != aJ {
		E = Y
		goto ak
	}
aj:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = b4
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = b4
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	cs = cr & 223
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(cs)
af:
	aR = c + q
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+19)))
	aS = int32(int64(aR) + int64(int32(20)<<(uint(Z)%32)))
	aT = l3
ao:
	t = aT & int32(int64(int32(2)<<(uint(Z)%32))+int64(int32(-1)))
	if int32(1)<<(uint(Z)%32) < 32769 {
		goto ap
	}
	aU = 2
	ct = *(*int32)(unsafe.Add(a, uint32(aS+int32(uint32(t)>>(uint(aU)%32))*20+t<<(uint(aU)%32)&12)))
	aa = ct
aq:
	if aa == 0 {
		goto a
	}
	ab = q + -20 + aa*20
	ac = c + ab
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cv != l3 {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aV == base.I32_trunc_sat_f64_u(i) {
		k = ab
		goto d
	}
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dR
	cw = Fn10130(m, b+176, b+160)
	a = m.M
	if cw != 0 {
		k = ab
		goto d
	}
ar:
	aT = t + 1
	goto ao
m:
	cn = Fn10005(m, y)
	a = m.M
	D = cn
	goto l
ag:
	y = base.F64_convert_i32_s(int32(10) << (uint(C) % 32))
	goto ah
as:
	aQ = E + 1
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	Y = aQ
	goto an
n:
	aL = s + 1
	goto al
am:
	aP = X + s>>3*20 + s<<1&14
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if cq == 0 {
		goto as
	}
	goto n
ap:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aS+t>>3*20+t<<1&14))))
	aa = cu
	goto aq
k:
	if base.F64_lt(p, float64(0)) != 0 {
		goto at
	}
	aW = 2147483647
au:
	if base.F64_ne(p, p) != 0 {
		goto av
	}
	aX = aW
aw:
	g = aX
	goto b
at:
	aW = -2147483648
	goto au
av:
	aX = 0
	goto aw
ab:
	g = ad + 1
	goto b
Y:
	if z == 1 {
		goto a
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	a2 = z * 24
	a3 = a1 + a2
	a4 = c + a3
	l = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+6)))
	if 11 < uint32(l) {
		goto ax
	}
	if l == 0 {
		g = a0
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ae = c + cD + 8
	af = 0
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cE == l3 {
		goto az
	}
	a5 = af + 1
	if l == a5 {
		goto a
	}
	ae = ae + 12
	af = a5
	goto ay
o:
	cP = *(*int32)(unsafe.Add(a, uint32(c+bo+a2)+8))
	bp = c + cP + K*12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq != base.I32_trunc_sat_f64_u(i) {
		goto aA
	}
	g = K
	goto b
az:
	K = af + 1
	bo = a1
	goto o
ax:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = n + a3
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	G = 32
aB:
	H = G << 1
	if G < l<<1 {
		G = H
		goto aB
	}
	ah = G + -1
	if a6 != 0 {
		be = a6
		goto aC
	}
	if uint32(H) < 8193 {
		goto aD
	}
	cF = Fn10019(m, H, 0)
	a = m.M
	u = cF
h:
	a9 = 2147483647
	if uint32(u) < uint32(a9) {
		goto aE
	}
	J = a9
aF:
	if l < 1 {
		goto aG
	}
	aj = 0
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(n+a7+8+aj*12)))
	ba = cL
aI:
	bb = ba & ah
	bc = 1
	bd = n + J + bb<<(uint(bc)%32)
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if cM != 0 {
		ba = bb + bc
		goto aI
	}
	ak = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(ak)
	if ak < l {
		aj = ak
		goto aH
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = J
	be = J
aC:
	bf = n + be
	bg = l3 & ah
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf+bg<<1))))
	if bh == 0 {
		goto p
	}
	bi = bh
	bj = bg
aJ:
	bk = bi & 65535
	cN = *(*int32)(unsafe.Add(a, uint32(n+a7+-4+bk*12)))
	if cN == l3 {
		goto aK
	}
	bl = 1
	bm = (bj + bl) & ah
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bf+bm<<(uint(bl)%32)))))
	if bn == 0 {
		goto p
	}
	bi = bn
	bj = bm
	goto aJ
q:
	if al == 0 {
		g = a0
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, _consts[12]))
	K = al
	bo = cO
	goto o
aD:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>3))+uint32(_consts[85]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[50]))))
	ai = a8 * 12
	o = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51])))
	cG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[52])))
	if uint32(cG) <= uint32(o) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51]))) = o + I
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[53]))
	cJ = 254
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(o)>>4)))) = uint8(cJ)
	if I == cH {
		u = o
		goto h
	}
	base.MemoryFill(m, n+o, int32(0), I)
	u = o
	goto h
aL:
	cK = Fn10019(m, I, 0)
	a = m.M
	u = cK
	goto h
aE:
	J = u
	goto aF
p:
	al = 0
	goto q
aK:
	al = bk
	goto q
aA:
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(bp+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(bq)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	dS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dT
	cQ = Fn10130(m, b+224, b+208)
	a = m.M
	if cQ != 0 {
		goto aM
	}
	br = 0
aN:
	g = br
	goto b
aM:
	br = K
	goto aN
y:
	bs = c + cR + am*24 + 8
	goto z
A:
	bt = 12
	goto B
H:
	bI = c + bG
	bJ = v << 3
	*(*float64)(unsafe.Add(a, uint32(bI+bJ+v&-8+8))) = cc
	*(*uint8)(unsafe.Add(a, uint32(bI+v+bJ&-64))) = uint8(ax)
	goto I
r:
	dr = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(e)>>4)))) = uint8(di)
	goto c
M:
	if e&8191 != 0 {
		goto c
	}
	goto r
L:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[95]))
	ar = dm + aq*12
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if dn&8 == dl {
		bP = aq
		goto aO
	}
	do = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bP = do
aO:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	dq = base.I32_rem_u_s(e-bP<<13, dp)
	if dq == 0 {
		goto r
	}
	goto c
O:
	P = 67
	goto P
Q:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(Q)+int64(int32(11))))>>3))+uint32(_consts[85]))))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[50]))))
	av = bU * 12
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[51])))
	dw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[52])))
	if !(uint32(dw) <= uint32(R)) {
		*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[51]))) = R + bV
		dx = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(R)>>4)))) = uint8(P)
		S = R
		goto j
	}
	dy = Fn10019(m, bV, P)
	a = m.M
	S = dy
	goto j
U:
	b9 = 67
	goto V
W:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ei
	Fn9222(m, l0, b+48, b+32, b+16, l3)
	a = m.M
	dL = m.ExcPending
	if dL == 0 {
		goto i
	}
X:
	return
}
