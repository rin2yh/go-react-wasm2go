package p22

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p21"
	"math"
	"unsafe"
)

func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, j, aq, ar, n, o, d, as, at, au, v, av, aw int32
	var ax, ay, w, g, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, p int32
	var aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, a4, r, s, t int32
	var c, y, z, a5, a6, a7, a8, A, B, a9, ba, C, h, D, E, bb int64
	var F, bc, G, H, I, J, K, L, N, O, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, P, Q, bv int64
	var R, bw, bx, by, bz, bA, bB, bC, S, T, U, V, W, X, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ, bR, bS int64
	var bT, bU, aa, ab, bV, bW, ac, bX, ad, ae, bY, bZ, b0, b1, b2, b3 int64
	var af, ag, b4, b5, b6, b7, k, b8, b9, ca, cb, cc, ah, cd, ai, ce int64
	var cf, aj, cg, ch, ak, ci, cj, al, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, f, cw, cx, u, am, cy, cz, l, cA, cB, cC float64
	an = m.G0
	b = an - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+960)) < 131073 {
		goto k
	}
	Fn390(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn795(m, b+928, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = 4679572065349533696
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn740(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(ct)
	d = n + o
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(as) < 2 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(at) {
		goto t
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn1040(m, b+912, b+528, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	Fn971(m, b+768, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	K = 4679574264372789248
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn739(m, b+896, b+496, b+480)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O&4294967167 != 67 {
		goto v
	}
	if N&4294967167 != 67 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn1843(m, b+880, b+432, b+416)
	a = m.M
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < 3 {
		am = float64(2)
		goto w
	}
	f = float64(2)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(g) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(g) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+aB+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1040(m, b+768, b+368, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn971(m, b+768, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 4679575363884417024
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn739(m, b+864, b+336, b+320)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+872))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if X&4294967167 != 67 {
		goto C
	}
	if W&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn1843(m, b+848, b+272, b+256)
	a = m.M
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	u = base.F64_add(f, float64(1))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(aG)) != 0 {
		f = u
		goto x
	}
	am = u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
s:
	if j < 6 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn795(m, b+768, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
D:
	aa = 4679576463396044800
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn740(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	p = base.I32_wrap_i64(ac)
	if p < 6 {
		goto j
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn795(m, b+768, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
E:
	af = 4679578662419300352
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn740(m, b+768, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto F
	}
	e = base.I32_trunc_sat_f64_u(l)
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if aL != e {
		goto G
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aM
G:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	if aN != e {
		goto H
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aO
H:
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP != e {
		goto I
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aQ
I:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	if aR != e {
		goto J
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aS
J:
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT != e {
		goto K
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aU
K:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV != e {
		goto L
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aW
L:
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	if aX != e {
		goto M
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aY
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aZ != e {
		goto N
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = a0
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn1037(m, b+768, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	q = base.I32_wrap_i64(ah)
	if q < 6 {
		goto c
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn795(m, b+832, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	al = 4679579761930928128
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn740(m, b+816, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		t = r
		goto Q
	}
q:
	t = b
Q:
	co = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
R:
	m.G0 = b + 3008
	return
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+au)+8))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		v = b + 768
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn845(m, b+768, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto l
v:
	if O != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cu, cv)
	goto l
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto y
S:
	w = -1
	goto T
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	goto g
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn789(m, b+768, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	goto B
z:
	if i&4398046511104 != 0 {
		x = b + 768
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn845(m, b+768, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	goto o
C:
	if X != 1 {
		goto h
	}
	if W != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cw, cx)
	goto o
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	goto D
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	goto E
c:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	goto O
F:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b8 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cA)
	goto c
P:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto R
}
func Fn94(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a7, b, a8, a9, ba, o, e, bb, W, bc, X, Y, bd, be, bf, bg int32
	var Z, bh, aa, ab, bi, bj, ac, bk, A, p, bl, B, q, r, s, bm int32
	var ad, ae, bn, bo, bp, bq, br, bs, bt, bu, bv, af, i, bw, bx, by int32
	var ag, bz, bA, bB, bC, ah, j, bD, bE, bF, ai, bG, bH, bI, bJ, bK int32
	var C, bL, bM, bN, t, bO, bP, D, E, F, bQ, bR, aj, ak, G, u int32
	var bS, bT, bU, bV, n, al, bW, v, am, bX, an, bY, H, ao, ap, bZ int32
	var b0, aq, ar, b1, as, b2, I, at, au, b3, av, b4, b5, J, K, L int32
	var b6 int32
	var c, aw, b7, b8, ax, b9, ca, ay, N, O, cb, az, aA, cc, cd, aB int64
	var aC, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aD, co, cp, cq, cr int64
	var cs, ct, k, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, aE, aF, cK, aG, cL, cM, cN, cO, cP, l, cQ, P, aH int64
	var cR, cS, Q, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, w, c9, da, db, dc, dd, de, aI, df, dg, R, aJ, aK int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, x, dt, du, dv int64
	var dw, aL, dx, dy, aM, aN, aO, aP, aQ, y, aR, dz, dA, aS, aT, aU int64
	var aV, aW, z, aX, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, aY, S, aZ, a0, dP, d, dQ, dR, dS, dT, dU, a1, dV, T float64
	var U, a2, a3, a4, a5, V, f, a6, dW, dX, g, h, dY float64
	_, _ = bm, br
	a7 = m.G0
	b = a7 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+912)) < 131073 {
		goto o
	}
	Fn390(m, b+912)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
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
	Fn92(m, b+896, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+1176)) = dN
	aw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+1184)) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto e
	}
	bb = 0
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	if W == bb {
		goto e
	}
	if uint32(l1) < uint32(W) {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, _consts[19]))
	X = int32(uint32(l1) >> 5)
	Y = bc + X&134217472 + X&224
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	b8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if b7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b8^-1) == 0 {
		goto e
	}
F:
	bd = *(*int32)(unsafe.Add(a, _consts[20]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l1)>>9)))) = uint8(be)
e:
	Fn233(m, b+896, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+1208)) = dO
	ax = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+1216)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto f
	}
	bg = 0
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
	if Z == bg {
		goto f
	}
	if uint32(l1) < uint32(Z) {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = int32(uint32(l1) >> 5)
	ab = bh + aa&134217472 + aa&224
	b9 = *(*int64)(unsafe.Add(a, uint32(ab)))
	ca = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if b9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ca^-1) == 0 {
		goto f
	}
G:
	bi = *(*int32)(unsafe.Add(a, _consts[20]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(l1)>>9)))) = uint8(bj)
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aY = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = base.I32_wrap_i64(ay) | base.I32_trunc_sat_f64_u(aY)
	if ac != 0 {
		goto H
	}
	N = 7
I:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = N
	if ac != 0 {
		goto J
	}
	S = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(l5))) = S
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+1208))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1216)))
	if O != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto c
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	Fn1867(m, b+2960, b+624, 92792, 1148664)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = a0
	if base.I32_wrap_i64(az) != 7 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto c
	}
M:
	A = base.I32_trunc_sat_f64_u(S)
	p = base.I32_wrap_i64(N)
	if p != 7 {
		goto N
	}
	if A == 0 {
		goto c
	}
N:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aA
	Fn1160(m, b+848, b+608, b+592)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = base.I32_trunc_sat_f64_u(dP)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if aC != 7 {
		goto p
	}
	if B != 0 {
		goto p
	}
	f = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	a6 = float64(0)
	if base.F64_gt(f, a6)|base.F64_lt(f, a6) != 1 {
		goto c
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	dh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn1160(m, b+2960, b+176, b+160)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP == 0 {
		goto O
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	D = b + 144
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto q
	}
	if E&2147483519 == 67 {
		goto q
	}
	dW = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dW) != 0) != 0 {
		F = D
		goto P
	}
q:
	F = b + 128
P:
	dp = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
g:
	m.G0 = b + 2976
	return
a:
	return
H:
	N = ay
	goto I
J:
	S = aY
	goto K
Q:
	Fn1758(m, 42, 67216)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1170(m, b+2960, b+112, b+96)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dw
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1216)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	dX = *(*float64)(unsafe.Add(a, uint32(e)+1208))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dX
	bR = 2
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[22]))))
	G = aj * 12
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	if uint32(bS) <= uint32(u) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23]))) = u + ak
	bT = *(*int32)(unsafe.Add(a, _consts[25]))
	bU = 72
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(u)>>4)))) = uint8(bU)
	n = u
S:
	al = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bW + n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	am = b + 80
	g = *(*float64)(unsafe.Add(a, uint32(am)))
	aM = *(*int64)(unsafe.Add(a, uint32(am)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto h
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aO = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aO) {
		goto U
	}
	aP = aO
V:
	y = aP
r:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b0 + n
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if y == 0 {
		goto W
	}
	aR = y
X:
	*(*int64)(unsafe.Add(a, uint32(aq+bZ)+16)) = aR
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	ar = b + 64
	h = *(*float64)(unsafe.Add(a, uint32(ar)))
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto i
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Y
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto Z
	}
	aV = aU
aa:
	z = aV
s:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = b3 + n
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	if z == 0 {
		goto ab
	}
	aX = z
ac:
	*(*int64)(unsafe.Add(a, uint32(av+8)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(n)
	if aL == 0 {
		goto Q
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	Fn529(m, b+2960, b+48, 92792, b+32, 1148736, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		goto ad
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	J = b + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto t
	}
	if K&2147483519 == 67 {
		goto t
	}
	dY = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dY) != 0) != 0 {
		L = J
		goto ae
	}
t:
	L = b
ae:
	dJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto g
p:
	q = o + B
	r = o + A
	s = base.I32_wrap_i64(aC)
	bm = base.B2i32(s != 72)
	ad = -129
	ae = 67
	d = float64(0)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	if s != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bn)
ah:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cg != 1 {
		goto u
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if ch != 1 {
		goto u
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	dR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_lt(dQ, dR) != 0 {
		goto v
	}
	f = float64(1)
	goto b
ag:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	Fn1167(m, b+864, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto ah
v:
	br = base.B2i32(p != 72)
	if p != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bs)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = d
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aD
	co = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if co != aD {
		goto ak
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_lt(d, dS) != 0 {
		goto w
	}
	f = float64(1)
	goto b
u:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	bp = Fn1862(m, b+560, b+544)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == -1 {
		goto v
	}
	f = float64(1)
	goto b
ai:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cn
	Fn1167(m, b+832, b+528)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto aj
w:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ct
	dT = *(*float64)(unsafe.Add(a, uint32(e)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dT
	if p != 72 {
		goto al
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	i = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(i) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bw) <= uint32(i) {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(bx) <= uint32(i) {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(o+by+i<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = k
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cK
	if base.I32_wrap_i64(aF) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(A)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	cL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	Fn1040(m, b+784, b+384, i)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
ao:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
l:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d
	if s != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bD) <= uint32(j) {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bE) <= uint32(j) {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(o+bF+j<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	Q = 1
	T = base.F64_reinterpret_i64(l)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = T
m:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	db = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	Fn1166(m, b+688, b+256, b+240, b+224, b+208)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aI+-1) {
		goto as
	}
	U = float64(0)
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(a2, U)|base.F64_lt(a2, U) == 1 {
		goto C
	}
	f = U
	goto b
ak:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cs
	bu = Fn1862(m, b+512, b+496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		goto w
	}
	f = float64(1)
	goto b
j:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aE
	goto k
al:
	if p&ad != ae {
		goto at
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	Fn584(m, b+2960, b+448, b+432)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	goto l
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto au
	}
	af = 0
av:
	i = af
	goto am
au:
	af = -1
	goto av
y:
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cx
	Fn1160(m, b+800, b+416, b+400)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto l
an:
	if k&4398046511104 != 0 {
		ag = b + 2960
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
at:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	Fn1160(m, b+2960, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cJ
	goto l
ap:
	if s&ad != ae {
		goto aw
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	Fn584(m, b+2960, b+336, b+320)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c2
	goto m
z:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ax
	}
	ah = 0
ay:
	j = ah
	goto aq
ax:
	ah = -1
	goto ay
A:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	Fn1160(m, b+752, b+304, b+288)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto m
d:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(B)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	cR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	Fn1040(m, b+2960, b+272, j)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	Q = cS
	T = dV
	goto B
ar:
	if l&4398046511104 == 0 {
		goto az
	}
	ai = b + 2960
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	P = cQ
	a1 = dU
aA:
	if base.I32_wrap_i64(P) != 0 {
		Q = P
		T = a1
		goto B
	}
	goto d
az:
	P = int64(uint64(l)>>43) & 255
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aA
aw:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	Fn1160(m, b+2960, b+368, b+352)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c8
	goto m
C:
	d = base.F64_add(d, float64(1))
	goto af
as:
	a3 = float64(0)
	if aI == 0 {
		f = a3
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	C = b + 192
	R = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if R != 1 {
		goto aB
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(C)))
	a5 = float64(0)
	t = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
n:
	if t == 0 {
		f = a3
		goto b
	}
	goto C
aB:
	V = *(*float64)(unsafe.Add(a, uint32(C)))
	if R&-129 == 67 {
		bL = 0
		bM = *(*int32)(unsafe.Add(a, _consts[1]))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(V))))
		t = base.B2i32(bN != bL)
		goto n
	}
	if R == 4 {
		t = base.F64_ne(V, float64(0))
		goto n
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto n
O:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto g
R:
	bV = Fn1760(m, ak, 72)
	a = m.M
	n = bV
	goto S
h:
	y = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto r
T:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
aC:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aD:
	y = base.I64_extend_i32_u(ap) | -2212217395085312
	goto r
U:
	aP = 9221120237041090560
	goto V
D:
	bX = 0
	an = Fn1738(m, bX, 4)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	H = an + bY
	aQ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(g, float64(0))
	if uint64(aQ) < 4294967296 {
		goto aE
	}
	ao = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao
	ap = an
	goto aD
aE:
	ao = 1
	goto aF
W:
	aR = -2243003720663040
	goto X
i:
	z = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto s
Y:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
aG:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aH:
	z = base.I64_extend_i32_u(au) | -2212217395085312
	goto s
Z:
	aV = 9221120237041090560
	goto aa
E:
	b1 = 0
	as = Fn1738(m, b1, 4)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = as + b2
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto aI
	}
	at = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = at
	au = as
	goto aH
aI:
	at = 1
	goto aJ
ab:
	aX = -2243003720663040
	goto ac
ad:
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	goto g
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, L, N, x, o, bN, bO, bP, bQ, c, bR, p, O int32
	var P, bS, Q, bT, R, y, bU, bV, S, bW, T, d, U, bX, V, bY int32
	var k, e, bZ, W, b0, X, Y, b1, b2, b3, Z, b4, aa, b5, b6, ab int32
	var b7, ac, ad, b8, b9, ca, ae, cb, af, ag, cc, ah, cd, ai, ce, aj int32
	var ak, cf, al, am, z, q, cg, ch, ci, cj, r, ck, cl, s, an, ao int32
	var ap, f, cm, cn, aq, co, cp, h, cq, l, A, ar, B, cr, cs, ct int32
	var C, D, E, cu, cv, as, at, cw, au, cx, av, aw, F, t, cy, cz int32
	var cA, cB, u, cC, cD, v, ax, ay, az, j, cE, cF, aA, cG, cH, i int32
	var cI, n, G, aB, H, cJ, cK, cL, I, J, K, cM, cN, aC, aD, cO int32
	var cP, aE, cQ, aF, aG, cR, cS, cT, cU, aH, cV, aI, aJ, cW, cX, cY int32
	var cZ, aK, c0, aL, aM, c1, c2, c3, c4, aN, c5, aO, aP, c6, c7, c8 int32
	var c9, aQ, da, aR, aS, db, dc, dd, de, df, aT, dg, aU, dh, di, dj int32
	var aV, dk, aW, dl, dm, dn, aX, do, aY, dp, dq, dr, aZ, ds, a0, dt int32
	var du, dv, a1, dw, a2, dx, dy, dz, a3, dA, a4, dB, dC, dD, a5, dE int32
	var a6, dF, dG, dH, a7, dI, a8, dJ, dK, dL, a9, dM, ba, dN, dO, dP int32
	var bb, dQ, bc, dR, dS, bd, be, dT, bf, dU, dV, dW, bg, dX, bh, dY int32
	var dZ, d0, bi, d1, bj, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei int32
	var bk, bl, ej, ek, el, em, w, bm, en, bn, bo, eo, bp, ep, eq, er int64
	var es, bq, br, bs, et, bt, eu, ev, ew, bu, ex, ey, bv, bw, bx, ez int64
	var eA, by, bz, bA, eB, eC, bB, bC, bD, eD, eE, eF, eG, bE, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, bF, bG, f3, f4, bH int64
	var f5, g, bI, bJ, f6, f7, f8, f9, ga, gb float64
	bK = m.G0
	b = bK - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bL-(b+848)) < 131073 {
		goto g
	}
	Fn390(m, b+848)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	L = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[22]))))
	x = L * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if uint32(bN) <= uint32(o) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23]))) = o + N
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	bP = 37
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(o)>>4)))) = uint8(bP)
	c = o
k:
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bR+c))) = l1
	p = c + 32
	O = 0
l:
	P = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = bS + p
	*(*uint8)(unsafe.Add(a, uint32(Q+-16))) = uint8(P)
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(Q+-24))) = bl
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bT + p
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(R+-8))) = bl
	y = O + 2
	if 6 != y {
		p = p + 32
		O = y
		goto l
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bV + c + y<<4
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(bU)
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bW+c)+4)) = 7
	T = 0
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	U = Fn1738(m, T, 6)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	V = U + bX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V))) = d + 78
	bY = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + k
	bZ = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bZ)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(U)
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	if W == bY {
		goto h
	}
	if uint32(c) < uint32(W) {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[19]))
	X = int32(uint32(c) >> 5)
	Y = b0 + X&134217472 + X&224
	ej = *(*int64)(unsafe.Add(a, uint32(Y)))
	ek = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if ej&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ek^-1) == 0 {
		goto h
	}
m:
	b1 = *(*int32)(unsafe.Add(a, _consts[20]))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>9)))) = uint8(b2)
h:
	b3 = 0
	Z = Fn1738(m, b3, 6)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + b4
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = d + 81
	b5 = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(Z)
	b6 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	if ab == b6 {
		goto i
	}
	if uint32(c) < uint32(ab) {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = int32(uint32(c) >> 5)
	ad = b7 + ac&134217472 + ac&224
	el = *(*int64)(unsafe.Add(a, uint32(ad)))
	em = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if el&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(em^-1) == 0 {
		goto i
	}
n:
	b8 = *(*int32)(unsafe.Add(a, _consts[20]))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(c)>>9)))) = uint8(b9)
i:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = k + ca
	f5 = *(*float64)(unsafe.Add(a, uint32(ae)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = f5
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	en = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = en
	Fn1170(m, b+832, b+624, b+608)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = 0
	ag = Fn1738(m, af, 6)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + cc
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah))) = d + 79
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	g = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = g
	cd = 0
	ai = Fn1738(m, cd, 6)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = ai + ce
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aj))) = d + 80
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	bI = base.F64_convert_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bI
	ak = b + 784
	cf = 16
	al = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[22]))))
	z = al * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	if uint32(cg) <= uint32(q) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23]))) = q + am
	ch = *(*int32)(unsafe.Add(a, _consts[25]))
	ci = 7
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(q)>>4)))) = uint8(ci)
	r = q
p:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(r)
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	s = cl + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	an = r + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto q
	}
	ap = ao
r:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ap
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	f = k + base.I32_trunc_sat_f64_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 434041037028460038
	cm = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(cm)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bI
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = g
	cn = 9
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cn)
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	if aq != 0 {
		goto s
	}
	co = 0
	cp = m.G0
	h = cp - 32
	m.G0 = h
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[30])))
	A = Fn1828(m, l, l)
	a = m.M
	ar = l << 3
	if ar == co {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+cr, B+70680, ar)
t:
	if l < 1 {
		goto u
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	C = 70680
	D = cs
	E = ct
v:
	bn = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if bn&-8796093022208 != -1618481116086272 {
		as = E
		goto w
	}
	cu = Fn1837(m, base.I32_wrap_i64(bn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(cu)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bo
	eo = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = eo
	Fn1834(m, A, D, h)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	as = cv
w:
	at = D + 1
	if l != at {
		C = C + 8
		D = at
		E = as
		goto v
	}
u:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(A)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	ep = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	Fn721(m, b+720, b+592, 1054056, b+576)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
x:
	es = *(*int64)(unsafe.Add(a, uint32(b)+792))
	au = b + 768
	cx = 3
	av = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[22]))))
	F = av * 12
	t = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	if uint32(cy) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = t + aw
	cz = *(*int32)(unsafe.Add(a, _consts[25]))
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(t)>>4)))) = uint8(cA)
	u = t
z:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(u)
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	v = cD + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cx)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ax = u + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto A
	}
	az = ay
B:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = az
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = k + base.I32_trunc_sat_f64_u(f6)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(es)
	cE = 1793
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(cE)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bJ
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bq
	cF = 3
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if aA != 0 {
		goto C
	}
	cG = 0
	cH = m.G0
	i = cH - 32
	m.G0 = i
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[33])))
	G = Fn1828(m, n, n)
	a = m.M
	aB = n << 3
	if aB == cG {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	cJ = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+cJ, H+70800, aB)
D:
	if n < 1 {
		goto E
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 70800
	J = cK
	K = cL
F:
	br = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if br&-8796093022208 != -1618481116086272 {
		aC = K
		goto G
	}
	cM = Fn1837(m, base.I32_wrap_i64(br))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(cM)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bs
	et = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = et
	Fn1834(m, G, J, i)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = cN
G:
	aD = J + 1
	if n != aD {
		I = I + 8
		J = aD
		K = aC
		goto F
	}
E:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(G)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	eu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ew
	Fn721(m, b+720, b+560, 1054128, b+544)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
H:
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = f7
	if uint32(base.I32_wrap_i64(bu)) < 3 {
		goto b
	}
	cP = 0
	aE = *(*int32)(unsafe.Add(a, _consts[18]))
	if aE == cP {
		goto b
	}
	if uint32(c) < uint32(aE) {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[19]))
	aF = int32(uint32(c) >> 5)
	aG = cQ + aF&134217472 + aF&224
	ex = *(*int64)(unsafe.Add(a, uint32(aG)))
	ey = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if ex&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ey^-1) == 0 {
		goto b
	}
I:
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(c)>>9)))) = uint8(cS)
b:
	bv = 4679326324500725760
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	Fn552(m, b+720, b+528)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = f8
	if uint32(base.I32_wrap_i64(bx)) < 3 {
		goto c
	}
	cU = 0
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	if aH == cU {
		goto c
	}
	if uint32(c) < uint32(aH) {
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, _consts[19]))
	aI = int32(uint32(c) >> 5)
	aJ = cV + aI&134217472 + aI&224
	ez = *(*int64)(unsafe.Add(a, uint32(aJ)))
	eA = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	if ez&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eA^-1) == 0 {
		goto c
	}
J:
	cW = *(*int32)(unsafe.Add(a, _consts[20]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
c:
	by = 4679603401430925312
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn552(m, b+720, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = f9
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto d
	}
	cZ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	if aK == cZ {
		goto d
	}
	if uint32(c) < uint32(aK) {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = int32(uint32(c) >> 5)
	aM = c0 + aL&134217472 + aL&224
	eB = *(*int64)(unsafe.Add(a, uint32(aM)))
	eC = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if eB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eC^-1) == 0 {
		goto d
	}
K:
	c1 = *(*int32)(unsafe.Add(a, _consts[20]))
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(c)>>9)))) = uint8(c2)
d:
	bB = 4679605050698366976
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	Fn552(m, b+720, b+496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ga
	if uint32(base.I32_wrap_i64(bD)) < 3 {
		goto e
	}
	c4 = 0
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	if aN == c4 {
		goto e
	}
	if uint32(c) < uint32(aN) {
		goto L
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = int32(uint32(c) >> 5)
	aP = c5 + aO&134217472 + aO&224
	eD = *(*int64)(unsafe.Add(a, uint32(aP)))
	eE = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if eD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eE^-1) == 0 {
		goto e
	}
L:
	c6 = *(*int32)(unsafe.Add(a, _consts[20]))
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(c)>>9)))) = uint8(c7)
e:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eG
	Fn1867(m, b+816, b+480, 68832, 1077672)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = gb
	if uint32(base.I32_wrap_i64(bE)) < 3 {
		goto f
	}
	c9 = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if aQ == c9 {
		goto f
	}
	if uint32(c) < uint32(aQ) {
		goto M
	}
	da = *(*int32)(unsafe.Add(a, _consts[19]))
	aR = int32(uint32(c) >> 5)
	aS = da + aR&134217472 + aR&224
	eH = *(*int64)(unsafe.Add(a, uint32(aS)))
	eI = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eI^-1) == 0 {
		goto f
	}
M:
	db = *(*int32)(unsafe.Add(a, _consts[20]))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(c)>>9)))) = uint8(dc)
f:
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd == 0 {
		goto N
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	Fn529(m, b+720, b+464, 70872, b+448, 1077744, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eO
	df = 0
	aT = Fn1738(m, df, 6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = aT + dg
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 83
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aT)
	dh = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dh == 0 {
		goto O
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eS
	Fn529(m, b+720, b+432, 70936, b+416, 1077816, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	dj = 0
	aV = Fn1738(m, dj, 6)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + dk
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + 84
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aV)
	dl = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dl == 0 {
		goto P
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	Fn529(m, b+720, b+400, 71000, b+384, 1078104, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e0
	dn = 0
	aX = Fn1738(m, dn, 6)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = aX + do
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = d + 85
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aX)
	dp = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dp == 0 {
		goto Q
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e4
	Fn529(m, b+720, b+368, 71136, b+352, 1078752, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e6
	dr = 0
	aZ = Fn1738(m, dr, 6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = aZ + ds
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a0))) = d + 86
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aZ)
	dt = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dt == 0 {
		goto R
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fa
	Fn529(m, b+720, b+336, 71152, b+320, 1079040, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fc
	dv = 0
	a1 = Fn1738(m, dv, 6)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = a1 + dw
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a2))) = d + 87
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a1)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dx == 0 {
		goto S
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fg
	Fn529(m, b+720, b+304, 71208, b+288, 1079256, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fi
	dz = 0
	a3 = Fn1738(m, dz, 6)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = a3 + dA
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a4))) = d + 88
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a3)
	dB = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dB == 0 {
		goto T
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fm
	Fn529(m, b+720, b+272, 71224, b+256, 1080408, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fo
	dD = 0
	a5 = Fn1738(m, dD, 6)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = a5 + dE
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a6))) = d + 89
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a5)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dF == 0 {
		goto U
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fs
	Fn529(m, b+720, b+240, 71448, b+224, 1081488, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	dH = 0
	a7 = Fn1738(m, dH, 6)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = a7 + dI
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a8))) = d + 90
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a7)
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dJ == 0 {
		goto V
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fy
	Fn529(m, b+720, b+208, 71520, b+192, 1083072, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fA
	dL = 0
	a9 = Fn1738(m, dL, 6)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = a9 + dM
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ba))) = d + 91
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a9)
	dN = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dN == 0 {
		goto W
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fE
	Fn529(m, b+720, b+176, 71696, b+160, 1084224, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fG
	dP = 0
	bb = Fn1738(m, dP, 6)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = bb + dQ
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bc))) = d + 92
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bb)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dR == 0 {
		goto X
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fK
	Fn529(m, b+720, b+144, 71776, b+128, 1084440, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fM
	bd = 0
	be = Fn1738(m, bd, 6)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = be + dT
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf))) = d + 93
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(be)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dU == 0 {
		goto Y
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	Fn529(m, b+720, b+112, 71800, b+96, 1084512, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fS
	dW = 0
	bg = Fn1738(m, dW, 6)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = bg + dX
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bh))) = d + 94
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bg)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dY == 0 {
		goto Z
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	Fn529(m, b+720, b+80, 71832, b+64, 1084728, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fY
	d0 = 0
	bi = Fn1738(m, d0, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = bi + d1
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bj))) = d + 95
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bi)
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if d2 == 0 {
		goto aa
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f2
	Fn529(m, b+720, b+48, 71848, b+32, 1084944, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bF
	bG = 4679562169744883712
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bG
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	Fn529(m, b+720, b+16, 70208, b, 1085016, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
		*(*int64)(unsafe.Add(a, uint32(l0))) = bH
		m.G0 = b + 2896
		return
	}
a:
	return
j:
	bQ = Fn1760(m, N, 37)
	a = m.M
	c = bQ
	goto k
o:
	cj = Fn1760(m, am, 7)
	a = m.M
	r = cj
	goto p
q:
	ap = an
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aq)
	goto x
y:
	cB = Fn1760(m, aw, 7)
	a = m.M
	u = cB
	goto z
A:
	az = ax
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aA)
	goto H
aa:
	Fn1758(m, 42, 67216)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1758(m, 42, 67216)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1758(m, 42, 67216)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1758(m, 42, 67216)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1758(m, 42, 67216)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1758(m, 42, 67216)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1758(m, 42, 67216)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1758(m, 42, 67216)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1758(m, 42, 67216)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1758(m, 42, 67216)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1758(m, 42, 67216)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1758(m, 42, 67216)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn1758(m, 42, 67216)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1758(m, 42, 67216)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, j, aq, ar, n, o, d, as, at, au, v, av, aw int32
	var ax, ay, w, g, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, p int32
	var aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, a4, r, s, t int32
	var c, y, z, a5, a6, a7, a8, A, B, a9, ba, C, h, D, E, bb int64
	var F, bc, G, H, I, J, K, L, N, O, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, P, Q, bv int64
	var R, bw, bx, by, bz, bA, bB, bC, S, T, U, V, W, X, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ, bR, bS int64
	var bT, bU, aa, ab, bV, bW, ac, bX, ad, ae, bY, bZ, b0, b1, b2, b3 int64
	var af, ag, b4, b5, b6, b7, k, b8, b9, ca, cb, cc, ah, cd, ai, ce int64
	var cf, aj, cg, ch, ak, ci, cj, al, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, f, cw, cx, u, am, cy, cz, l, cA, cB, cC float64
	an = m.G0
	b = an - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+960)) < 131073 {
		goto k
	}
	Fn390(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn795(m, b+928, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = 4679572065349533696
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn740(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(ct)
	d = n + o
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(as) < 2 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(at) {
		goto t
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn1040(m, b+912, b+528, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	Fn971(m, b+768, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	K = 4679574264372789248
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn739(m, b+896, b+496, b+480)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O&4294967167 != 67 {
		goto v
	}
	if N&4294967167 != 67 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn1843(m, b+880, b+432, b+416)
	a = m.M
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < 3 {
		am = float64(2)
		goto w
	}
	f = float64(2)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(g) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(g) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+aB+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1040(m, b+768, b+368, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn971(m, b+768, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 4679575363884417024
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn739(m, b+864, b+336, b+320)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+872))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if X&4294967167 != 67 {
		goto C
	}
	if W&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn1843(m, b+848, b+272, b+256)
	a = m.M
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	u = base.F64_add(f, float64(1))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(aG)) != 0 {
		f = u
		goto x
	}
	am = u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
s:
	if j < 6 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn795(m, b+768, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
D:
	aa = 4679576463396044800
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn740(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	p = base.I32_wrap_i64(ac)
	if p < 6 {
		goto j
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn795(m, b+768, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
E:
	af = 4679578662419300352
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn740(m, b+768, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto F
	}
	e = base.I32_trunc_sat_f64_u(l)
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if aL != e {
		goto G
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aM
G:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	if aN != e {
		goto H
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aO
H:
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP != e {
		goto I
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aQ
I:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	if aR != e {
		goto J
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aS
J:
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT != e {
		goto K
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aU
K:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV != e {
		goto L
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aW
L:
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	if aX != e {
		goto M
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aY
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aZ != e {
		goto N
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = a0
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn1037(m, b+768, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	q = base.I32_wrap_i64(ah)
	if q < 6 {
		goto c
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn795(m, b+832, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	al = 4679579761930928128
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn740(m, b+816, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		t = r
		goto Q
	}
q:
	t = b
Q:
	co = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
R:
	m.G0 = b + 3008
	return
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+au)+8))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		v = b + 768
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn845(m, b+768, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto l
v:
	if O != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cu, cv)
	goto l
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto y
S:
	w = -1
	goto T
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	goto g
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn789(m, b+768, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	goto B
z:
	if i&4398046511104 != 0 {
		x = b + 768
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn845(m, b+768, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	goto o
C:
	if X != 1 {
		goto h
	}
	if W != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cw, cx)
	goto o
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	goto D
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	goto E
c:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	goto O
F:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b8 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cA)
	goto c
P:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto R
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b4, b, b5, b6, C, ax, ay, R, D, b7, b8, b9, ca, i, cb, az int32
	var cc, aA, cd, w, ce, aB, cf, aC, aD, cg, ch, ci, S, cj, ck, cl int32
	var E, cm, cn, co, r, s, cp, cq, c, aE, T, cr, cs, ct, aF, aG int32
	var aH, aI, U, cu, V, W, cv, cw, cx, cy, cz, cA, x, X, cB, cC int32
	var cD, F, cE, aJ, aK, G, aL, cF, H, cG, Y, cH, cI, cJ, I, cK int32
	var cL, cM, aM, aN, aO, Z, J, cN, cO, cP, K, L, cQ, cR, t, cS int32
	var cT, d, aP, aa, cU, cV, cW, aQ, aR, aS, aT, ab, cX, ac, ad, cY int32
	var cZ, c0, c1, c2, c3, y, z, u, c4, k, aU, aV, c5, N, c6, aW int32
	var v, c7, c8, e, aX, ae, c9, da, db, aY, aZ, a0, a1, af, dc, ag int32
	var ah, dd, de, A, a2, a3, a4, ai, O, df, dg, dh, B, P, a5, di int32
	var a6, dj, aj, a7, a8, dk, dl, a9, dm, dn, do, dp, dq, dr, ba, ds int32
	var bb, dt, du, dv, dw int32
	var f, ak, dx, dy, dz, dA, bc, dB, dC, al, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, bd, dL, dM, be, o, bf, bg, dN, dO, dP, dQ, dR, bh, bi int64
	var dS, bj, am, dT, dU, dV, an, dW, dX, bk, dY, dZ, d0, d1, bl, bm int64
	var d2, d3, d4, d5, bn, d6, d7, ao, d8, d9, ea, eb, ap, l, bo, bp int64
	var ec, g, ed, ee, ef, eg, eh, ei, bq, p, br, bs, ej, ek, el, em int64
	var en, bt, bu, bv, eo, ep, bw, eq, er, es, et, eu, ev, ew, bx, ex int64
	var ey, ez, by, q, bz, bA, eA, eB, eC, eD, eE, bB, eF, eG, eH, eI int64
	var bC, bD, bE, bF, bG, bH, bI, Q, bJ, n, bK, bL, bM, eJ, h, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, aq, e2, bN, e3, e4, e5, e6, e7, e8, e9, bO int64
	var fa, bP, bQ, bR, bS, ar, fb, fc, fd, fe, ff, bT, fg, fh, bU, bV float64
	var bW, bX, as, at, bY, bZ, b0, b1, b2, au, fi, fj, fk, fl, av, fm float64
	var fn, fo, fp, fq, fr, fs, b3, aw, j, ft float64
	b4 = m.G0
	b = b4 - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b5-(b+1152)) < 131073 {
		goto s
	}
	Fn390(m, b+1152)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[22]))))
	R = ax * 12
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23])))
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	if uint32(b7) <= uint32(D) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23]))) = D + ay
	b8 = *(*int32)(unsafe.Add(a, _consts[25]))
	b9 = 37
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(D)>>4)))) = uint8(b9)
	i = D
E:
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cb+i))) = l1
	az = 0
	cc = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = cc + i + az
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aA)+16)) = uint8(az)
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cd+i)+4)) = 1
	w = C + i
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = fa
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto i
	}
	ce = 0
	aB = *(*int32)(unsafe.Add(a, _consts[18]))
	if aB == ce {
		goto i
	}
	if uint32(i) < uint32(aB) {
		goto F
	}
	cf = *(*int32)(unsafe.Add(a, _consts[19]))
	aC = int32(uint32(i) >> 5)
	aD = cf + aC&134217472 + aC&224
	dx = *(*int64)(unsafe.Add(a, uint32(aD)))
	dy = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	if dx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(dy^-1) == 0 {
		goto i
	}
F:
	cg = *(*int32)(unsafe.Add(a, _consts[20]))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(i)>>9)))) = uint8(ch)
i:
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dA
	Fn1867(m, b+1136, b+720, 93744, 1249752)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(bc+-1) {
		goto G
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) != 1 {
		goto j
	}
b:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	m.G0 = b + 3216
	return
a:
	return
D:
	ca = Fn1760(m, ay, 37)
	a = m.M
	i = ca
	goto E
t:
	Fn1758(m, 42, 68032)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dE
	Fn1867(m, b+1120, b+688, 68192, 1249824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if dF != 1 {
		goto H
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_eq(fb, float64(11)) != 0 {
		goto I
	}
H:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dH
	Fn1867(m, b+1104, b+672, 68192, 1249896)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if dI != 1 {
		goto b
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_ne(fc, float64(10)) != 0 {
		goto b
	}
I:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dK
	Fn248(m, b+3200, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = base.I32_wrap_i64(bd)
	if r != 33 {
		goto J
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dM
	s = b + 1040
	cp = 0
	cq = m.G0
	c = cq - 48
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = *(*float64)(unsafe.Add(a, uint32(b+640)))
	T = aE + base.I32_trunc_sat_f64_u(fd)
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if cr == cp {
		goto K
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cs != 0 {
		goto L
	}
K:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = be
c:
	bg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	dN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dN
	aF = base.I32_wrap_i64(bg)
	if aF == 33 {
		goto M
	}
	if aF != 6 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665131079630323712
u:
	m.G0 = c + 48
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dR
	aG = b + 624
	aH = 7664
	aI = 6
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if bh&-129 == 67 {
		goto O
	}
	x = 0
d:
	bT = base.F64_convert_i32_s(x)
P:
	bi = bd & 4294967295
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = bT
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dS
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_eq(fg, float64(0)) != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 2
	fh = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.B2i32(bi != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fh) != 0))
Q:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dT
	if 1 < uint64(am+-1) {
		goto R
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto v
	}
k:
	if ak&4294967295 == 0 {
		goto S
	}
	bl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bl
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	Fn529(m, b+3200, b+544, 93744, b+528, 1250040, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d5
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(bn+-1) {
		goto T
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto w
	}
x:
	if bi != 0 {
		goto y
	}
	fi = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fi) != 0 {
		goto y
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aN = 72
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[22]))))
	Z = aM * 12
	J = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[24])))
	if uint32(cN) <= uint32(J) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23]))) = J + aO
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(J)>>4)))) = uint8(aN)
	K = J
V:
	L = C + K
	ap = 4646307440562798592
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(K)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bo
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	ec = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
	Fn214(m, b+1088, b+224, b+208, b+192, b+176)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ee
	Fn471(m, b+3200, b+160, b+144, b+128, b+112)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eg
W:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eT
X:
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eX
	Fn529(m, b+3200, b+96, 93728, b+80, 1250184, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e1
	Fn1867(m, b+3200, b+64, 93760, 1250256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aq
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e2
	if aq == 0 {
		goto t
	}
	if aq != 7 {
		goto Y
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto t
	}
Y:
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[27]))
	ba = Fn1738(m, dq, 6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = ba + ds
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bb))) = dr + 306
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(ba)
	bN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e5
	Fn1183(m, b+3200, b+48, b+32)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(w)))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e9
	Fn213(m, b+3200, du, b+16, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
G:
	if bc == 0 {
		goto j
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dC
	S = b + 704
	al = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if al != 1 {
		goto Z
	}
	bR = *(*float64)(unsafe.Add(a, uint32(S)))
	bS = float64(0)
	E = base.F64_gt(bR, bS) | base.F64_lt(bR, bS)
l:
	if E != 0 {
		goto b
	}
	goto j
Z:
	ar = *(*float64)(unsafe.Add(a, uint32(S)))
	if al&-129 == 67 {
		cj = 0
		ck = *(*int32)(unsafe.Add(a, _consts[1]))
		cl = *(*int32)(unsafe.Add(a, uint32(ck+base.I32_trunc_sat_f64_u(ar))))
		E = base.B2i32(cl != cj)
		goto l
	}
	if al == 4 {
		E = base.F64_ne(ar, float64(0))
		goto l
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(ar) != 0)
	goto l
J:
	bT = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67))
	goto P
L:
	ct = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aE+ct)))
	if o == 0 {
		bf = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bf
		goto c
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto c
	}
	if o&4398046511104 != 0 {
		Fn1739(m, c+32, o)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665148671816368128
	goto u
M:
	dO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dP
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	fe = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fe))
	goto u
O:
	ff = *(*float64)(unsafe.Add(a, uint32(aG)))
	U = base.I32_trunc_sat_f64_u(ff)
	if aH == U {
		x = 1
		goto d
	}
	cu = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V + U
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if cv != aI {
		goto aa
	}
	if bh == 195 {
		goto ab
	}
	cw = Fn1848(m, aH, U, aI)
	a = m.M
	x = cw
	goto d
aa:
	x = cu
	goto d
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	cz = *(*int32)(unsafe.Add(a, uint32(W+6)))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	x = base.B2i32(cx == cy) & base.B2i32(cz == cA)
	goto d
v:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dX
	Fn1867(m, b+1072, b+592, 67896, 1249968)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aJ)
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	aK = C + aJ
	at = *(*float64)(unsafe.Add(a, uint32(aK)+1160))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = base.I64_extend_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = at
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bk != 1 {
		goto ac
	}
	H = base.B2i32(G == 1) & base.F64_eq(bY, at)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(H)
	goto k
R:
	if am == 0 {
		goto k
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dV
	X = b + 608
	an = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if an != 1 {
		goto ad
	}
	bW = *(*float64)(unsafe.Add(a, uint32(X)))
	bX = float64(0)
	F = base.F64_gt(bW, bX) | base.F64_lt(bW, bX)
n:
	if F == 0 {
		goto k
	}
	goto v
ad:
	as = *(*float64)(unsafe.Add(a, uint32(X)))
	if an&-129 == 67 {
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[1]))
		cD = *(*int32)(unsafe.Add(a, uint32(cC+base.I32_trunc_sat_f64_u(as))))
		F = base.B2i32(cD != cB)
		goto n
	}
	if an == 4 {
		F = base.F64_ne(as, float64(0))
		goto n
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(as) != 0)
	goto n
ac:
	aL = base.I32_wrap_i64(bk)
	if aL&-129 != 67 {
		goto ae
	}
	if G&127 == 67 {
		dY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = dZ
		d0 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = d0
		d1 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = d1
		cF = Fn1850(m, b+576, b+560)
		a = m.M
		H = cF
		goto m
	}
ae:
	if aL != G {
		H = 0
		goto m
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(bY) == base.I32_trunc_sat_f64_u(at))
	goto m
S:
	Fn1758(m, 42, 67216)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d9
	Fn230(m, b+3200, cK, b+496)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eb
	goto X
T:
	if bn == 0 {
		goto x
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d7
	Y = b + 512
	ao = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if ao != 1 {
		goto af
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(Y)))
	b2 = float64(0)
	I = base.F64_gt(b1, b2) | base.F64_lt(b1, b2)
o:
	if I == 0 {
		goto x
	}
	goto w
af:
	au = *(*float64)(unsafe.Add(a, uint32(Y)))
	if ao&-129 == 67 {
		cH = 0
		cI = *(*int32)(unsafe.Add(a, _consts[1]))
		cJ = *(*int32)(unsafe.Add(a, uint32(cI+base.I32_trunc_sat_f64_u(au))))
		I = base.B2i32(cJ != cH)
		goto o
	}
	if ao == 4 {
		I = base.F64_ne(au, float64(0))
		goto o
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto o
y:
	if r != 33 {
		goto ag
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ei
	t = b + 896
	cS = 0
	cT = m.G0
	d = cT - 48
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	fj = *(*float64)(unsafe.Add(a, uint32(b+480)))
	aa = aP + base.I32_trunc_sat_f64_u(fj)
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cU == cS {
		goto ah
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cV != 0 {
		goto ai
	}
ah:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bq
e:
	bs = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bs
	ej = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ej
	aQ = base.I32_wrap_i64(bs)
	if aQ == 33 {
		goto aj
	}
	if aQ != 6 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665131079630323712
z:
	m.G0 = d + 48
	em = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	aR = b + 464
	aS = 7664
	aT = 6
	bt = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if bt&-129 == 67 {
		goto al
	}
	y = 0
f:
	av = base.F64_convert_i32_s(y)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = av
	if base.F64_eq(av, float64(0)) != 0 {
		goto p
	}
	bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	z = b + 448
	u = b + 432
	c4 = m.G0
	k = c4 - 32
	m.G0 = k
	bw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if bw != 1 {
		goto an
	}
	eq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	fm = *(*float64)(unsafe.Add(a, uint32(z)))
	fn = *(*float64)(unsafe.Add(a, uint32(u)))
	N = base.B2i32(eq == 1) & base.F64_eq(fm, fn)
q:
	m.G0 = k + 32
	if N != 0 {
		goto p
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ew
	Fn1867(m, b+3200, b+416, 31320, 1250112)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bx
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ex
	aW = base.I32_wrap_i64(bx)
	if aW != 33 {
		goto ao
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ez
	v = b + 864
	c7 = 0
	c8 = m.G0
	e = c8 - 48
	m.G0 = e
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	fq = *(*float64)(unsafe.Add(a, uint32(b+400)))
	ae = aX + base.I32_trunc_sat_f64_u(fq)
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c9 == c7 {
		goto ap
	}
	da = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if da != 0 {
		goto aq
	}
ap:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = by
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = by
g:
	bA = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bA
	eA = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eA
	aY = base.I32_wrap_i64(bA)
	if aY == 33 {
		goto ar
	}
	if aY != 6 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665131079630323712
A:
	m.G0 = e + 48
	eD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eE
	aZ = b + 384
	a0 = 7648
	a1 = 8
	bB = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if bB&-129 == 67 {
		goto at
	}
	A = 0
h:
	aw = base.F64_convert_i32_s(A)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aw
	if base.F64_eq(aw, float64(0)) != 0 {
		goto p
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	a3 = 72
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[22]))))
	ai = a2 * 12
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	df = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	if uint32(df) <= uint32(O) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23]))) = O + a4
	dg = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dg+int32(uint32(O)>>4)))) = uint8(a3)
	B = O
aw:
	P = C + B
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	bC = 4647873145120751616
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	a5 = b + 368
	j = *(*float64)(unsafe.Add(a, uint32(a5)))
	bE = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto r
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto ax
	}
	bG = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bG) {
		goto ay
	}
	bH = bG
az:
	Q = bH
B:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = dl + B
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	if Q == 0 {
		goto aA
	}
	bJ = Q
aB:
	*(*int64)(unsafe.Add(a, uint32(a9+dk)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = n
	bK = 4647873145120751616
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(B)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eJ
	Fn214(m, b+1056, b+352, b+336, b+320, b+304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eL
	Fn471(m, b+3200, b+288, b+272, b+256, b+240)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eN
aC:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eR
	goto W
U:
	cP = Fn1760(m, aO, aN)
	a = m.M
	K = cP
	goto V
ag:
	av = base.F64_convert_i32_u(base.B2i32(2 < uint32(r&-5)) & base.B2i32(r&-129 != 67))
	goto am
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aP+cW)))
	if p == 0 {
		br = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = br
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = br
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn1739(m, d+32, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
ak:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665148671816368128
	goto z
aj:
	ek = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = el
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	fk = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fk))
	goto z
al:
	fl = *(*float64)(unsafe.Add(a, uint32(aR)))
	ab = base.I32_trunc_sat_f64_u(fl)
	if aS == ab {
		y = 1
		goto f
	}
	cX = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ac + ab
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cY != aT {
		goto aD
	}
	if bt == 195 {
		goto aE
	}
	cZ = Fn1848(m, aS, ab, aT)
	a = m.M
	y = cZ
	goto f
aD:
	y = cX
	goto f
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ad+6)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	y = base.B2i32(c0 == c1) & base.B2i32(c2 == c3)
	goto f
p:
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eP
	goto aC
an:
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aV = base.I32_wrap_i64(bw)
	if aV&-129 != 67 {
		goto aF
	}
	if aU&-129 == 67 {
		er = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = er
		es = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = es
		et = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(k))) = et
		eu = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eu
		c5 = Fn1850(m, k+16, k)
		a = m.M
		N = c5
		goto q
	}
aF:
	if aV != aU {
		N = 0
		goto q
	}
	fo = *(*float64)(unsafe.Add(a, uint32(z)))
	fp = *(*float64)(unsafe.Add(a, uint32(u)))
	N = base.B2i32(base.I32_trunc_sat_f64_u(fo) == base.I32_trunc_sat_f64_u(fp))
	goto q
ao:
	if aW == 6 {
		goto aG
	}
	b3 = float64(0)
aH:
	aw = b3
	goto au
aq:
	db = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aX+db)))
	if q == 0 {
		bz = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bz
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bz
		goto g
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = q
		goto g
	}
	if q&4398046511104 != 0 {
		Fn1739(m, e+32, q)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto g
as:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665148671816368128
	goto A
ar:
	eB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eC
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	fr = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fr))
	goto A
at:
	fs = *(*float64)(unsafe.Add(a, uint32(aZ)))
	af = base.I32_trunc_sat_f64_u(fs)
	if a0 == af {
		A = 1
		goto h
	}
	dc = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + af
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dd != a1 {
		goto aI
	}
	if bB == 195 {
		goto aJ
	}
	de = Fn1848(m, a0, af, a1)
	a = m.M
	A = de
	goto h
aI:
	A = dc
	goto h
aJ:
	eF = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	eG = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	eH = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	eI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	A = base.B2i32(eF == eG) & base.B2i32(eH == eI)
	goto h
aG:
	b3 = float64(1)
	goto aH
av:
	dh = Fn1760(m, a4, a3)
	a = m.M
	B = dh
	goto aw
r:
	Q = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto B
ax:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto r
	}
aK:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	a8 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aL:
	Q = base.I64_extend_i32_u(a8) | -2212217395085312
	goto B
ay:
	bH = 9221120237041090560
	goto az
C:
	di = 0
	a6 = Fn1738(m, di, 4)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = a6 + dj
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(j, float64(0))
	if uint64(bI) < 4294967296 {
		goto aM
	}
	a7 = 2
aN:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a7
	a8 = a6
	goto aL
aM:
	a7 = 1
	goto aN
aA:
	bJ = -2243003720663040
	goto aB
}
func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bn, b, bo, bp, j, d, A, B, bq, br, bs, n, C, bt, bu, bv int32
	var o, bw, bx, D, by, bz, bA, p, bB, bC, bD, E, bE, bF, bG, q int32
	var bH, bI, ah, bJ, bK, ai, bL, aj, ak, F, r, bM, bN, bO, bP, s int32
	var bQ, bR, t, al, am, an, f, ao, ap, bS, bT, e, bU, k, G, aq int32
	var H, bV, bW, bX, I, J, K, bY, bZ, ar, as, b0, b1, L, b2, b3 int32
	var b4, u, b5, b6, at, au, b7, b8, b9, ca, N, cb, cc, cd, v, av int32
	var ce, cf, cg, aw, ax, O, w, ch, ci, cj, ck, l, cl, ay, x, az int32
	var cm, cn, co, cp, cq, cr, cs int32
	var c, ct, cu, P, cv, g, cw, cx, cy, Q, cz, cA, cB, cC, cD, cE int64
	var aA, cF, cG, R, cH, cI, aB, cJ, cK, cL, cM, cN, cO, cP, aC, cQ int64
	var cR, S, cS, cT, aD, aE, cU, cV, aF, cW, h, aG, cX, cY, aH, aI int64
	var aJ, aK, cZ, c0, c1, c2, aL, aM, c3, aN, c4, c5, c6, c7, c8, y int64
	var c9, da, db, dc, dd, de, df, dg, T, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, z, dw, dx, dy, U, aO, dz, aP int64
	var aQ, dA, dB, aR, aS, aT, aU, aV, aW, aX, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, aY, dP, V, W, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, aZ int64
	var X, a0, Y, a1, a2, Z, dY, aa, a3, a4, a5, a6, ab, dZ, d0, a7 float64
	var a8, a9, ba, ac, d1, bb, bc, bd, be, ad, i, d2, d3, d4, bf, bg float64
	var bh, ae, d5, bi, bj, af, bk, bl, bm, ag, d6, d7 float64
	bn = m.G0
	b = bn - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+1072)) < 131073 {
		goto j
	}
	Fn390(m, b+1072)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	X = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(A) & 255
	a0 = base.F64_convert_i32_u(l1)
	if 1 < uint32((A+-1)&255) {
		goto u
	}
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	aa = Y
	g = 7
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cw
	if 1 < uint64(g+-1) {
		goto v
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto m
	}
n:
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	d7 = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	Fn1867(m, b+3120, b+64, 70648, 1144632)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	Fn1166(m, b+3120, b+48, b+32, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
b:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cs == 0 {
		goto w
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dX
x:
	m.G0 = b + 3136
	return
a:
	return
o:
	aa = float64(0)
	g = 7
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a0
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	dY = *(*float64)(unsafe.Add(a, uint32(d)+600))
	aa = dY
	g = cv
	goto l
u:
	if A&255 == 0 {
		goto o
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	B = b + 768
	P = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if P != 1 {
		goto y
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(B)))
	a2 = float64(0)
	n = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
d:
	if n == 0 {
		goto o
	}
	goto k
y:
	Z = *(*float64)(unsafe.Add(a, uint32(B)))
	if P&-129 == 67 {
		bq = 0
		br = *(*int32)(unsafe.Add(a, _consts[1]))
		bs = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(Z))))
		n = base.B2i32(bs != bq)
		goto d
	}
	if P == 4 {
		n = base.F64_ne(Z, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto d
m:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	Fn1867(m, b+3120, b+736, 80112, 1143192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cB
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dZ
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cD
	Fn1867(m, b+3120, b+720, 80136, 1143264)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d0
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aA+-1) {
		goto z
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto p
	}
	goto b
v:
	if g == 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	C = b + 752
	Q = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if Q != 1 {
		goto A
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(C)))
	a6 = float64(0)
	o = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
e:
	if o == 0 {
		goto n
	}
	goto m
A:
	ab = *(*float64)(unsafe.Add(a, uint32(C)))
	if Q&-129 == 67 {
		bt = 0
		bu = *(*int32)(unsafe.Add(a, _consts[1]))
		bv = *(*int32)(unsafe.Add(a, uint32(bu+base.I32_trunc_sat_f64_u(ab))))
		o = base.B2i32(bv != bt)
		goto e
	}
	if Q == 4 {
		o = base.F64_ne(ab, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0)
	goto e
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cI
	Fn1867(m, b+3120, b+688, 91592, 1143336)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	Fn1867(m, b+960, b+672, 66672, 1272504)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	Fn1159(m, b+1040, b+656, b+640, b+624)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aC+-1) {
		goto B
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto q
	}
r:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aF
C:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cW
	h = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	i = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = base.I32_trunc_sat_f64_u(i)
	aG = h & 4294967295
	if aG != 7 {
		goto D
	}
	if ah == 0 {
		goto b
	}
D:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cY
	Fn1867(m, b+3120, b+544, 91592, 1143480)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cZ
	Fn1162(m, b+3120, b+528, b+512, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a0
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c1
	d2 = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d2
	d3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = b + 944
	bL = 2
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[22]))))
	F = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	if uint32(bM) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = r + ak
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(r)>>4)))) = uint8(bO)
	s = r
F:
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_convert_i32_u(s)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bR + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	al = s + 16
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto G
	}
	an = am
H:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = j + base.I32_trunc_sat_f64_u(d4)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c2)
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = d3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	if ap != 0 {
		goto I
	}
	bS = 0
	bT = m.G0
	e = bT - 32
	m.G0 = e
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[40])))
	G = Fn1828(m, k, k)
	a = m.M
	aq = k << 3
	if aq == bS {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bV, H+91880, aq)
J:
	if k < 1 {
		goto K
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 91880
	J = bW
	K = bX
L:
	aL = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aL&-8796093022208 != -1618481116086272 {
		ar = K
		goto M
	}
	bY = Fn1837(m, base.I32_wrap_i64(aL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bY)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aM
	c3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = c3
	Fn1834(m, G, J, e)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bZ
M:
	as = J + 1
	if k != as {
		I = I + 8
		J = as
		K = ar
		goto L
	}
K:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(G)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	Fn721(m, b+3120, b+480, 1055784, b+464)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
N:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	Fn1166(m, b+3120, b+448, b+432, b+416, b+400)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l5))) = de
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	if 1 < uint64(h+-1) {
		goto O
	}
	bf = float64(0)
	if base.F64_gt(i, bf)|base.F64_lt(i, bf) == 0 {
		af = i
		goto P
	}
Q:
	if aG != 72 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	at = 1
	bi = base.F64_convert_i32_u(b5)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	au = at & base.F64_eq(bi, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(au)
	if au != 1 {
		goto T
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	Fn273(m, b+928, b+352, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
T:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	Fn1867(m, b+912, b+320, 91496, 1143840)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	Fn1867(m, b+896, b+304, 82768, 1143912)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	Fn1157(m, b+3120, b+288, b+272)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dw
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bj
	if 1 < uint64(z+-1) {
		goto U
	}
	af = bj
P:
	bk = float64(0)
	if base.F64_gt(af, bk)|base.F64_lt(af, bk) == 1 {
		goto s
	}
c:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[22]))))
	O = aw * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	if uint32(ch) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23]))) = w + ax
	ci = *(*int32)(unsafe.Add(a, _consts[25]))
	cj = 72
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(w)>>4)))) = uint8(cj)
	l = w
W:
	cl = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ay + l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	az = l + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	Fn1867(m, b+928, b+160, 82768, 1144056)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dI
	Fn1179(m, b+3120, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	Fn245(m, b+3120, l1, b+112, b+96)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dO
	Fn267(m, b+3120, l1, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
z:
	if aA == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cG
	D = b + 704
	R = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if R != 1 {
		goto X
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(D)))
	ba = float64(0)
	p = base.F64_gt(a9, ba) | base.F64_lt(a9, ba)
f:
	if p == 0 {
		goto b
	}
	goto p
X:
	ac = *(*float64)(unsafe.Add(a, uint32(D)))
	if R&-129 == 67 {
		by = 0
		bz = *(*int32)(unsafe.Add(a, _consts[1]))
		bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(ac))))
		p = base.B2i32(bA != by)
		goto f
	}
	if R == 4 {
		p = base.F64_ne(ac, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto f
q:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	Fn1867(m, b+3120, b+592, 91592, 1143408)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	Fn1160(m, b+1024, b+576, b+560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto C
B:
	if aC == 0 {
		goto r
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	E = b + 608
	S = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if S != 1 {
		goto Y
	}
	bd = *(*float64)(unsafe.Add(a, uint32(E)))
	be = float64(0)
	q = base.F64_gt(bd, be) | base.F64_lt(bd, be)
g:
	if q == 0 {
		goto r
	}
	goto q
Y:
	ad = *(*float64)(unsafe.Add(a, uint32(E)))
	if S&-129 == 67 {
		bE = 0
		bF = *(*int32)(unsafe.Add(a, _consts[1]))
		bG = *(*int32)(unsafe.Add(a, uint32(bF+base.I32_trunc_sat_f64_u(ad))))
		q = base.B2i32(bG != bE)
		goto g
	}
	if S == 4 {
		q = base.F64_ne(ad, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0)
	goto g
E:
	bP = Fn1760(m, ak, 7)
	a = m.M
	s = bP
	goto F
G:
	an = al
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ap)
	goto N
s:
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aO
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dz
	av = base.I32_wrap_i64(aO)
	if av == 72 {
		goto Z
	}
	if av == 0 {
		goto aa
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aQ
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	Fn529(m, b+3120, b+192, 304, b+176, 1143984, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	goto c
t:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dy
	N = b + 256
	U = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if U != 1 {
		goto ab
	}
	bl = *(*float64)(unsafe.Add(a, uint32(N)))
	bm = float64(0)
	v = base.F64_gt(bl, bm) | base.F64_lt(bl, bm)
h:
	if v == 0 {
		goto c
	}
	goto s
U:
	if z == 0 {
		goto c
	}
	goto t
O:
	if h == 0 {
		goto c
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	L = b + 384
	T = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if T != 1 {
		goto ac
	}
	bg = *(*float64)(unsafe.Add(a, uint32(L)))
	bh = float64(0)
	u = base.F64_gt(bg, bh) | base.F64_lt(bg, bh)
i:
	if u != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	goto t
ac:
	ae = *(*float64)(unsafe.Add(a, uint32(L)))
	if T&-129 == 67 {
		b2 = 0
		b3 = *(*int32)(unsafe.Add(a, _consts[1]))
		b4 = *(*int32)(unsafe.Add(a, uint32(b3+base.I32_trunc_sat_f64_u(ae))))
		u = base.B2i32(b4 != b2)
		goto i
	}
	if T == 4 {
		u = base.F64_ne(ae, float64(0))
		goto i
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto i
R:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = di
	Fn1167(m, b+3120, b+368)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	at = base.B2i32(dj == 1)
	bi = d5
	goto S
ab:
	ag = *(*float64)(unsafe.Add(a, uint32(N)))
	if U&-129 == 67 {
		cb = 0
		cc = *(*int32)(unsafe.Add(a, _consts[1]))
		cd = *(*int32)(unsafe.Add(a, uint32(cc+base.I32_trunc_sat_f64_u(ag))))
		v = base.B2i32(cd != cb)
		goto h
	}
	if U == 4 {
		v = base.F64_ne(ag, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto h
aa:
	Fn1758(m, 42, 67216)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d6))
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	dC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	Fn610(m, b+3120, b+240, b+224, b+208)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	goto c
V:
	ck = Fn1760(m, ax, 72)
	a = m.M
	l = ck
	goto W
w:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto x
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bm, b, bn, bo, j, d, A, B, bp, bq, br, n, C, bs, bt, bu int32
	var o, bv, bw, D, bx, by, bz, p, bA, bB, bC, E, bD, bE, bF, q int32
	var bG, bH, ah, bI, bJ, ai, bK, aj, ak, F, r, bL, bM, bN, bO, s int32
	var bP, bQ, t, al, am, an, f, bR, bS, ao, bT, bU, e, bV, k, G int32
	var ap, H, bW, bX, bY, I, J, K, bZ, b0, aq, ar, b1, b2, L, b3 int32
	var b4, b5, u, b6, b7, as, at, b8, b9, ca, cb, N, cc, cd, ce, v int32
	var au, cf, cg, ch, av, aw, O, w, ci, cj, ck, cl, l, cm, ax, x int32
	var ay, cn, co, cp, cq, cr, cs, ct int32
	var c, cu, cv, P, cw, g, cx, cy, cz, Q, cA, cB, cC, cD, cE, cF int64
	var az, cG, cH, R, cI, cJ, aA, cK, cL, cM, cN, cO, cP, cQ, aB, cR int64
	var cS, S, cT, cU, aC, aD, cV, cW, aE, cX, h, aF, cY, cZ, aG, aH int64
	var aI, aJ, c0, c1, c2, c3, aK, aL, c4, aM, c5, c6, c7, c8, c9, y int64
	var da, db, dc, dd, de, df, dg, dh, T, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, z, dx, dy, dz, U, aN, dA, aO int64
	var aP, dB, dC, aQ, aR, aS, aT, aU, aV, aW, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, aX, dQ, V, W, dR, dS, dT, dU, dV int64
	var dW, dX, dY, aY int64
	var X, aZ, Y, a0, a1, Z, dZ, aa, a2, a3, a4, a5, ab, d0, d1, a6 float64
	var a7, a8, a9, ac, d2, ba, bb, bc, bd, ad, i, d3, d4, d5, be, bf float64
	var bg, ae, d6, bh, bi, af, bj, bk, bl, ag, d7, d8 float64
	bm = m.G0
	b = bm - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+1072)) < 131073 {
		goto j
	}
	Fn390(m, b+1072)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	X = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(A) & 255
	aZ = base.F64_convert_i32_u(l1)
	if 1 < uint32((A+-1)&255) {
		goto u
	}
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	aa = Y
	g = 7
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	if 1 < uint64(g+-1) {
		goto v
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto m
	}
n:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	d8 = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	Fn1867(m, b+3120, b+64, 70656, 1146216)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	Fn1166(m, b+3120, b+48, b+32, b+16, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
b:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ct == 0 {
		goto w
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
x:
	m.G0 = b + 3136
	return
a:
	return
o:
	aa = float64(0)
	g = 7
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aZ
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	dZ = *(*float64)(unsafe.Add(a, uint32(d)+600))
	aa = dZ
	g = cw
	goto l
u:
	if A&255 == 0 {
		goto o
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cv
	B = b + 768
	P = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if P != 1 {
		goto y
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(B)))
	a1 = float64(0)
	n = base.F64_gt(a0, a1) | base.F64_lt(a0, a1)
d:
	if n == 0 {
		goto o
	}
	goto k
y:
	Z = *(*float64)(unsafe.Add(a, uint32(B)))
	if P&-129 == 67 {
		bp = 0
		bq = *(*int32)(unsafe.Add(a, _consts[1]))
		br = *(*int32)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(Z))))
		n = base.B2i32(br != bp)
		goto d
	}
	if P == 4 {
		n = base.F64_ne(Z, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto d
m:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	Fn1867(m, b+3120, b+736, 80112, 1145568)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cC
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d0
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	Fn1867(m, b+3120, b+720, 80136, 1145640)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cF
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d1
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(az+-1) {
		goto z
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto p
	}
	goto b
v:
	if g == 0 {
		goto n
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	C = b + 752
	Q = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if Q != 1 {
		goto A
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(C)))
	a5 = float64(0)
	o = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
e:
	if o == 0 {
		goto n
	}
	goto m
A:
	ab = *(*float64)(unsafe.Add(a, uint32(C)))
	if Q&-129 == 67 {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[1]))
		bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(ab))))
		o = base.B2i32(bu != bs)
		goto e
	}
	if Q == 4 {
		o = base.F64_ne(ab, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0)
	goto e
p:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	Fn1867(m, b+3120, b+688, 91720, 1145712)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d2
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cK
	Fn1867(m, b+960, b+672, 66672, 1273080)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cQ
	Fn1159(m, b+1040, b+656, b+640, b+624)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aB+-1) {
		goto B
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto q
	}
r:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aE
C:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cX
	h = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	i = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = base.I32_trunc_sat_f64_u(i)
	aF = h & 4294967295
	if aF != 7 {
		goto D
	}
	if ah == 0 {
		goto b
	}
D:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cZ
	Fn1867(m, b+3120, b+544, 91720, 1145856)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aI
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aG
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	Fn1162(m, b+3120, b+528, b+512, b+496)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aZ
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	d3 = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d3
	d4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = b + 944
	bK = 3
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[22]))))
	F = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	if uint32(bL) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = r + ak
	bM = *(*int32)(unsafe.Add(a, _consts[25]))
	bN = 7
	*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(r)>>4)))) = uint8(bN)
	s = r
F:
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_convert_i32_u(s)
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bQ + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bK)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bP)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	al = s + 16
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto G
	}
	an = am
H:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = j + base.I32_trunc_sat_f64_u(d5)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c3)
	bR = 707
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bR)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = d4
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4681064652384239616
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4607182418800017408
	bS = 3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bS)
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	if ao != 0 {
		goto I
	}
	bT = 0
	bU = m.G0
	e = bU - 32
	m.G0 = e
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[42])))
	G = Fn1828(m, k, k)
	a = m.M
	ap = k << 3
	if ap == bT {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bW, H+92120, ap)
J:
	if k < 1 {
		goto K
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 92120
	J = bX
	K = bY
L:
	aK = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aK&-8796093022208 != -1618481116086272 {
		aq = K
		goto M
	}
	bZ = Fn1837(m, base.I32_wrap_i64(aK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bZ)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = c4
	Fn1834(m, G, J, e)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b0
M:
	ar = J + 1
	if k != ar {
		I = I + 8
		J = ar
		K = aq
		goto L
	}
K:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(G)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	Fn721(m, b+3120, b+480, 1056216, b+464)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
N:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c9
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	da = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dd
	Fn1166(m, b+3120, b+448, b+432, b+416, b+400)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l5))) = df
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	if 1 < uint64(h+-1) {
		goto O
	}
	be = float64(0)
	if base.F64_gt(i, be)|base.F64_lt(i, be) == 0 {
		af = i
		goto P
	}
Q:
	if aF != 72 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	as = 1
	bh = base.F64_convert_i32_u(b6)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	at = as & base.F64_eq(bh, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(at)
	if at != 1 {
		goto T
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = do
	Fn273(m, b+928, b+352, b+336)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
T:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dq
	Fn1867(m, b+912, b+320, 91496, 1145928)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ds
	Fn1867(m, b+896, b+304, 91752, 1146000)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	Fn1157(m, b+3120, b+288, b+272)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dx
	bi = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bi
	if 1 < uint64(z+-1) {
		goto U
	}
	af = bi
P:
	bj = float64(0)
	if base.F64_gt(af, bj)|base.F64_lt(af, bj) == 1 {
		goto s
	}
c:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[22]))))
	O = av * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	if uint32(ci) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23]))) = w + aw
	cj = *(*int32)(unsafe.Add(a, _consts[25]))
	ck = 72
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(w)>>4)))) = uint8(ck)
	l = w
W:
	cm = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ax + l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	ay = l + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, ax+ay, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dF
	Fn1867(m, b+928, b+160, 82768, 1146144)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dJ
	Fn1179(m, b+3120, b+144, b+128)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	Fn245(m, b+3120, l1, b+112, b+96)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dP
	Fn267(m, b+3120, l1, b+80)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
z:
	if az == 0 {
		goto b
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cH
	D = b + 704
	R = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if R != 1 {
		goto X
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(D)))
	a9 = float64(0)
	p = base.F64_gt(a8, a9) | base.F64_lt(a8, a9)
f:
	if p == 0 {
		goto b
	}
	goto p
X:
	ac = *(*float64)(unsafe.Add(a, uint32(D)))
	if R&-129 == 67 {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[1]))
		bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(ac))))
		p = base.B2i32(bz != bx)
		goto f
	}
	if R == 4 {
		p = base.F64_ne(ac, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto f
q:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	Fn1867(m, b+3120, b+592, 91720, 1145784)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	Fn1160(m, b+1024, b+576, b+560)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto C
B:
	if aB == 0 {
		goto r
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cS
	E = b + 608
	S = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if S != 1 {
		goto Y
	}
	bc = *(*float64)(unsafe.Add(a, uint32(E)))
	bd = float64(0)
	q = base.F64_gt(bc, bd) | base.F64_lt(bc, bd)
g:
	if q == 0 {
		goto r
	}
	goto q
Y:
	ad = *(*float64)(unsafe.Add(a, uint32(E)))
	if S&-129 == 67 {
		bD = 0
		bE = *(*int32)(unsafe.Add(a, _consts[1]))
		bF = *(*int32)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(ad))))
		q = base.B2i32(bF != bD)
		goto g
	}
	if S == 4 {
		q = base.F64_ne(ad, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0)
	goto g
E:
	bO = Fn1760(m, ak, 7)
	a = m.M
	s = bO
	goto F
G:
	an = al
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ao)
	goto N
s:
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dA
	au = base.I32_wrap_i64(aN)
	if au == 72 {
		goto Z
	}
	if au == 0 {
		goto aa
	}
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dB
	Fn529(m, b+3120, b+192, 304, b+176, 1146072, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
	goto c
t:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dz
	N = b + 256
	U = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if U != 1 {
		goto ab
	}
	bk = *(*float64)(unsafe.Add(a, uint32(N)))
	bl = float64(0)
	v = base.F64_gt(bk, bl) | base.F64_lt(bk, bl)
h:
	if v == 0 {
		goto c
	}
	goto s
U:
	if z == 0 {
		goto c
	}
	goto t
O:
	if h == 0 {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	L = b + 384
	T = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if T != 1 {
		goto ac
	}
	bf = *(*float64)(unsafe.Add(a, uint32(L)))
	bg = float64(0)
	u = base.F64_gt(bf, bg) | base.F64_lt(bf, bg)
i:
	if u != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	goto t
ac:
	ae = *(*float64)(unsafe.Add(a, uint32(L)))
	if T&-129 == 67 {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[1]))
		b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(ae))))
		u = base.B2i32(b5 != b3)
		goto i
	}
	if T == 4 {
		u = base.F64_ne(ae, float64(0))
		goto i
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto i
R:
	di = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	Fn1167(m, b+3120, b+368)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	as = base.B2i32(dk == 1)
	bh = d6
	goto S
ab:
	ag = *(*float64)(unsafe.Add(a, uint32(N)))
	if U&-129 == 67 {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[1]))
		ce = *(*int32)(unsafe.Add(a, uint32(cd+base.I32_trunc_sat_f64_u(ag))))
		v = base.B2i32(ce != cc)
		goto h
	}
	if U == 4 {
		v = base.F64_ne(ag, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto h
aa:
	Fn1758(m, 42, 67216)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	dD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	Fn610(m, b+3120, b+240, b+224, b+208)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	goto c
V:
	cl = Fn1760(m, aw, 72)
	a = m.M
	l = cl
	goto W
w:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	goto x
}
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cB, b, cC, cD, i, aJ, aK, V, E, cE, cF, cG, cH, g, cI, F int32
	var aL, aM, cJ, aN, cK, aO, aP, cL, n, v, cM, aQ, cN, aR, aS, cO int32
	var cP, W, cQ, cR, cS, G, w, cT, cU, c, aT, X, cV, cW, cX, aU int32
	var aV, aW, aX, Y, cY, Z, aa, cZ, c0, c1, c2, c3, c4, A, x, c5 int32
	var c6, d, aY, ab, c7, c8, c9, aZ, a0, a1, a2, ac, da, ad, ae, db int32
	var dc, B, dd, a3, de, df, af, dg, dh, a4, j, a5, di, dj, dk, dl int32
	var a6, ag, f, a7, dm, dn, a8, do, dp, ah, dq, dr, ds, a9, ai, dt int32
	var du, dv, H, k, I, dw, ba, dx, bb, bc, dy, dz, dA, bd, aj, dB int32
	var dC, dD, J, dE, dF, dG, dH, dI, ak, dJ, dK, dL, K, be, dM, dN int32
	var bf, bg, bh, al, L, dO, dP, dQ, dR, y, dS, bi, dT, bj, dU, bk int32
	var dV, bl, dW, bm, bn, bo, dX, bp, bq, am, dY, dZ, d0, C, d1, d2 int32
	var N, br, d3, bs, bt, an, O, d4, d5, d6, d7, P, d8, d9, Q, bu int32
	var bv, bw, z, ea, eb, bx, ec, ed, o, ee, D, ao, by, ap, ef, eg int32
	var eh, aq, ar, as, ei, ej, bz, bA, ek, el, em, en, h, bB, at, eo int32
	var ep, eq, er, es int32
	var e, bC, bD, et, eu, bE, ev, ew, au, ex, ey, bF, q, bG, bH, ez int64
	var eA, eB, eC, eD, bI, eE, eF, bJ, r, bK, bL, eG, eH, eI, eJ, eK int64
	var bM, eL, eM, eN, eO, R, bN, eP, eQ, eR, bO, bP, eS, eT, eU, eV int64
	var eW, eX, bQ, eY, eZ, e0, s, e1, av, bR, e2, e3, bS, e4, e5, aw int64
	var t, bT, bU, e6, e7, ax, p, e8, e9, bV, fa, fb, bW, fc, fd, ay int64
	var bX, bY, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, bZ, fo, fp, fq int64
	var fr, fs, ft, fu, b0, b1, fv, fw, fx, fy, az, fz, fA, aA, b2, fB int64
	var fC, fD, fE, fF, fG, fH, S, b3, fI, fJ, fK, fL, fM, b4, fN, fO int64
	var aB, fP, fQ, b5, b6, fR, b7, fS, fT, fU, T, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, b8, u, b9, f4, f5, f6, f7, f8, f9 int64
	var ga, ca, cb, cc, cd, aC, gb, gc, gd, ce, ge, gf, gg, cf, cg, gh float64
	var gi, gj, gk, ch, gl, ci, aD, gm, cj, ck, cl, cm, aE, l, gn, cn float64
	var co, cp, cq, aF, gp, aG, cr, cs, ct, aH, cu, gq, gr, cv, cw, cx float64
	var cy, cz, aI, cA, gs, U, gt, gu, gv float64
	_, _, _ = dg, em, er
	cB = m.G0
	b = cB - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cC-(b+1024)) < 131073 {
		goto x
	}
	Fn390(m, b+1024)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
x:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[22]))))
	V = aJ * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	cE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[24])))
	if uint32(cE) <= uint32(E) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23]))) = E + aK
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	cG = 37
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(E)>>4)))) = uint8(cG)
	g = E
I:
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cI+g))) = l1
	F = g + 32
	aL = 0
J:
	aM = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = cJ + F
	*(*uint8)(unsafe.Add(a, uint32(aN+-16))) = uint8(aM)
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aN+-24))) = bC
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = cK + F
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(aO+-8))) = bC
	aP = aL + 2
	if 2 != aP {
		F = F + 32
		aL = aP
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cL+g)+4)) = 2
	n = i + g
	ga = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = ga
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(bD)
	v = base.I32_wrap_i64(bD)
	if uint32(v) < 3 {
		goto k
	}
	cM = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	if aQ == cM {
		goto k
	}
	if uint32(g) < uint32(aQ) {
		goto K
	}
	cN = *(*int32)(unsafe.Add(a, _consts[19]))
	aR = int32(uint32(g) >> 5)
	aS = cN + aR&134217472 + aR&224
	et = *(*int64)(unsafe.Add(a, uint32(aS)))
	eu = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if et&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eu^-1) == 0 {
		goto k
	}
K:
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(g)>>9)))) = uint8(cP)
k:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bE+-1) {
		goto L
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto y
	}
l:
	if v != 33 {
		goto M
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eF
	x = b + 832
	c5 = 0
	c6 = m.G0
	d = c6 - 48
	m.G0 = d
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = *(*float64)(unsafe.Add(a, uint32(b+656)))
	ab = aY + base.I32_trunc_sat_f64_u(ge)
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c7 == c5 {
		goto N
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if c8 != 0 {
		goto O
	}
N:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bJ
c:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bL
	eG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	aZ = base.I32_wrap_i64(bL)
	if aZ == 33 {
		goto P
	}
	if aZ != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
z:
	m.G0 = d + 48
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eK
	a0 = b + 640
	a1 = 7648
	a2 = 8
	bM = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if bM&-129 == 67 {
		goto R
	}
	B = 0
d:
	cg = base.F64_convert_i32_s(B)
S:
	if base.F64_eq(cg, float64(0)) != 0 {
		goto m
	}
T:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = i + dd
	gh = *(*float64)(unsafe.Add(a, uint32(a3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = gh
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eR
	Fn1159(m, b+992, b+624, b+608, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if bP == 72 {
		goto U
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eT
	Fn469(m, b+976, b+576)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eV
	af = b + 560
	dg = 0
	dh = m.G0
	a4 = 48
	j = dh - a4
	m.G0 = j
	gi = *(*float64)(unsafe.Add(a, uint32(af)))
	eW = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eX
	a5 = base.I32_trunc_sat_f64_u(gi)
	Fn1834(m, a5, 4, j+16)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[45]))
	dj = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_s(di - dj)
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bQ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bQ
	eY = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = eY
	Fn1834(m, a5, 5, j)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, _consts[43])) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, _consts[44])) = e0
	m.G0 = j + a4
U:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[27]))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a6 = base.I32_trunc_sat_f64_u(gj)
	ag = i + a6
	f = dk
b:
	if bP != 72 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 <= f {
		goto n
	}
	if uint32(a7) <= uint32(f) {
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dm) <= uint32(f) {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(i+dn+f<<3)))
	if s == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(s) {
		goto W
	}
	p = 1
	k = f + 1
	l = base.F64_reinterpret_i64(s)
f:
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = l
	I = base.I32_wrap_i64(p)
	if uint32(I) < 3 {
		goto o
	}
	dw = 0
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
	if ba == dw {
		goto o
	}
	if uint32(g) < uint32(ba) {
		goto X
	}
	dx = *(*int32)(unsafe.Add(a, _consts[19]))
	bb = int32(uint32(g) >> 5)
	bc = dx + bb&134217472 + bb&224
	e8 = *(*int64)(unsafe.Add(a, uint32(bc)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	if e8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(e9^-1) == 0 {
		goto o
	}
X:
	dy = *(*int32)(unsafe.Add(a, _consts[20]))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(g)>>9)))) = uint8(dz)
o:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = i + dA
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	gn = *(*float64)(unsafe.Add(a, uint32(bd)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gn
	if bV != 6 {
		goto Y
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fb
	Fn993(m, b+768, b+400)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(bW+-1) {
		goto Z
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+768))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto A
	}
B:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fv
	Fn1159(m, b+3072, b+288, b+272, b+256)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = az
	if 1 < uint64(az+-1) {
		goto aa
	}
	cr = float64(0)
	if base.F64_gt(aG, cr)|base.F64_lt(aG, cr) == 1 {
		f = k
		goto b
	}
D:
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	if p != 1 {
		goto ab
	}
	if b2 != 1 {
		goto g
	}
	if base.F64_eq(l, cu) != 0 {
		f = k
		goto b
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = i + dN
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fF
	gq = *(*float64)(unsafe.Add(a, uint32(bf)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = gq
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fH
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[22]))))
	al = bg * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23])))
	dO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	if uint32(dO) <= uint32(L) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23]))) = L + bh
	dP = *(*int32)(unsafe.Add(a, _consts[25]))
	dQ = 37
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(L)>>4)))) = uint8(dQ)
	y = L
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dS+y))) = g
	bi = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dT + y + bi
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bj)+16)) = uint8(bi)
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dU+y)+4)) = 1
	bk = i + y
	*(*uint8)(unsafe.Add(a, uint32(bk)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(bk)+8)) = l
	dV = 0
	bl = Fn1738(m, dV, 6)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = bl + dW
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bm))) = dl + 5
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = i + bn
	gr = *(*float64)(unsafe.Add(a, uint32(bo)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bn)
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	fI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fM
	Fn1166(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(b4+-1) {
		goto ae
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = float64(0)
	bp = base.F64_gt(cv, cw) | base.F64_lt(cv, cw)
	if bp != 0 {
		goto E
	}
	if bp != 0 {
		goto af
	}
	cx = float64(1)
ag:
	U = cx
	N = 2
p:
	br = b + 864
	d3 = 2
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[22]))))
	an = bs * 12
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	d4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	if uint32(d4) <= uint32(O) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23]))) = O + bt
	d5 = *(*int32)(unsafe.Add(a, _consts[25]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(O)>>4)))) = uint8(d6)
	P = O
ai:
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_convert_i32_u(P)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = d9 + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bu = P + 16
	bv = 2147483647
	if uint32(bu) < uint32(bv) {
		goto aj
	}
	bw = bv
ak:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bw
	gt = *(*float64)(unsafe.Add(a, uint32(b)+864))
	z = i + base.I32_trunc_sat_f64_u(gt)
	ea = 6
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = U
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = base.F64_convert_i32_u(bl)
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eb)
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if bx != 0 {
		goto al
	}
	ec = 0
	ed = m.G0
	o = ed - 32
	m.G0 = o
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[48])))
	ao = Fn1828(m, D, D)
	a = m.M
	by = D << 3
	if by == ec {
		goto am
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+ef, ap+66720, by)
am:
	if D < 1 {
		goto an
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 66720
	ar = eg
	as = eh
ao:
	b5 = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if b5&-8796093022208 != -1618481116086272 {
		bz = as
		goto ap
	}
	ei = Fn1837(m, base.I32_wrap_i64(b5))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(ei)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b6
	fR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = fR
	Fn1834(m, ao, ar, o)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = ej
ap:
	bA = ar + 1
	if D != bA {
		aq = aq + 8
		ar = bA
		as = bz
		goto ao
	}
an:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ao)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	fS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	Fn721(m, b+3072, b+96, 1052112, b+80)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
aq:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
	fV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f2
	Fn1696(m, b+3072, b+64, b+48, b+32, b+16, b)
	a = m.M
	el = m.ExcPending
	if el == 0 {
		f = k
		goto b
	}
a:
	return
H:
	cH = Fn1760(m, aK, 37)
	a = m.M
	g = cH
	goto I
m:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	m.G0 = b + 3088
	return
y:
	if v != 33 {
		goto ar
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ey
	w = b + 848
	cT = 0
	cU = m.G0
	c = cU - 48
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(b+688)))
	X = aT + base.I32_trunc_sat_f64_u(gb)
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if cV == cT {
		goto as
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cW != 0 {
		goto at
	}
as:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
h:
	bH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	ez = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ez
	aU = base.I32_wrap_i64(bH)
	if aU == 33 {
		goto au
	}
	if aU != 6 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
F:
	m.G0 = c + 48
	eC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eD
	aV = b + 672
	aW = 7664
	aX = 6
	bI = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bI&-129 == 67 {
		goto aw
	}
	A = 0
i:
	ce = base.F64_convert_i32_s(A)
ax:
	if base.F64_ne(ce, float64(0)) != 0 {
		goto T
	}
	goto l
L:
	if bE == 0 {
		goto l
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ew
	W = b + 704
	au = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if au != 1 {
		goto ay
	}
	cc = *(*float64)(unsafe.Add(a, uint32(W)))
	cd = float64(0)
	G = base.F64_gt(cc, cd) | base.F64_lt(cc, cd)
q:
	if G == 0 {
		goto l
	}
	goto y
ay:
	aC = *(*float64)(unsafe.Add(a, uint32(W)))
	if au&-129 == 67 {
		cQ = 0
		cR = *(*int32)(unsafe.Add(a, _consts[1]))
		cS = *(*int32)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(aC))))
		G = base.B2i32(cS != cQ)
		goto q
	}
	if au == 4 {
		G = base.F64_ne(aC, float64(0))
		goto q
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto q
ar:
	ce = base.F64_convert_i32_u(base.B2i32(2 < uint32(v&-5)) & base.B2i32(v&-129 != 67))
	goto ax
at:
	cX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aT+cX)))
	if q == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bG
		goto h
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto h
	}
	if q&4398046511104 != 0 {
		Fn1739(m, c+32, q)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
av:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto F
au:
	eA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eB
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	gc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gc))
	goto F
aw:
	gd = *(*float64)(unsafe.Add(a, uint32(aV)))
	Y = base.I32_trunc_sat_f64_u(gd)
	if aW == Y {
		A = 1
		goto i
	}
	cY = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + Y
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cZ != aX {
		goto az
	}
	if bI == 195 {
		goto aA
	}
	c0 = Fn1848(m, aW, Y, aX)
	a = m.M
	A = c0
	goto i
az:
	A = cY
	goto i
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aa+6)))
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	A = base.B2i32(c1 == c2) & base.B2i32(c3 == c4)
	goto i
M:
	if v == 6 {
		goto aB
	}
	cf = float64(0)
aC:
	cg = cf
	goto S
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aY+c9)))
	if r == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bK
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK
		goto c
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto c
	}
	if r&4398046511104 != 0 {
		Fn1739(m, d+32, r)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto z
P:
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eI
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	gf = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto z
R:
	gg = *(*float64)(unsafe.Add(a, uint32(a0)))
	ac = base.I32_trunc_sat_f64_u(gg)
	if a1 == ac {
		B = 1
		goto d
	}
	da = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = ad + ac
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if db != a2 {
		goto aD
	}
	if bM == 195 {
		goto aE
	}
	dc = Fn1848(m, a1, ac, a2)
	a = m.M
	B = dc
	goto d
aD:
	B = da
	goto d
aE:
	eL = *(*int64)(unsafe.Add(a, uint32(ae+4)))
	eM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	eN = *(*int64)(unsafe.Add(a, uint32(ae+4)))
	eO = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	B = base.B2i32(eL == eM) & base.B2i32(eN == eO)
	goto d
aB:
	cf = float64(1)
	goto aC
n:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if f3 != 0 {
		goto aF
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(gu) == 0 {
		goto m
	}
aF:
	em = 0
	en = m.G0
	h = en - 16
	m.G0 = h
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*float64)(unsafe.Add(a, _consts[44]))
	at = bB + base.I32_trunc_sat_f64_u(gv)
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(eo) < 5 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if 4 < uint32(ep) {
		goto aH
	}
aG:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(h))) = b8
j:
	er = 0
	f4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[43])) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[44])) = f5
	m.G0 = h + 16
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f7
	Fn839(m, b+3072, b+512)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto m
V:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e5
	Fn613(m, b+3072, b+544)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	gm = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = i + base.I32_trunc_sat_f64_u(gm)
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dq) < 3 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dr) <= 2 {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	t = *(*int64)(unsafe.Add(a, uint32(i+ds)+16))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
s:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(bU+-1) {
		goto aJ
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		p = aw
		k = f
		l = aD
		goto f
	}
	goto n
G:
	p = bS
	k = f + 1
	l = ci
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a6)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	Fn1040(m, b+3072, b+496, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bS = e3
	ci = gl
	goto G
W:
	if s&4398046511104 == 0 {
		goto aK
	}
	a8 = b + 3072
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	av = e1
	ch = gk
aL:
	if base.I32_wrap_i64(av) != 0 {
		bS = av
		ci = ch
		goto G
	}
	goto e
aK:
	av = int64(uint64(s)>>43) & 255
	ch = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aL
r:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	goto s
aI:
	if t&4398046511104 != 0 {
		a9 = b + 784
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
aJ:
	if bU == 0 {
		p = aw
		k = f
		l = aD
		goto f
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e7
	ai = b + 528
	ax = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if ax != 1 {
		goto aM
	}
	cl = *(*float64)(unsafe.Add(a, uint32(ai)))
	cm = float64(0)
	H = base.F64_gt(cl, cm) | base.F64_lt(cl, cm)
t:
	if H != 0 {
		goto n
	}
	p = aw
	k = f
	l = aD
	goto f
aM:
	aE = *(*float64)(unsafe.Add(a, uint32(ai)))
	if ax&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[1]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aE))))
		H = base.B2i32(dv != dt)
		goto t
	}
	if ax == 4 {
		H = base.F64_ne(aE, float64(0))
		goto t
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto t
Y:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	Fn1867(m, b+3072, b+480, 66696, 1254504)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gp
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	fo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fu
	Fn1166(m, b+3072, b+464, b+448, b+432, b+416)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto C
A:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	Fn1867(m, b+912, b+368, 66696, 1062984)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fi
	Fn1166(m, b+3072, b+352, b+336, b+320, b+304)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto C
Z:
	if bW == 0 {
		goto B
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fd
	aj = b + 384
	ay = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if ay != 1 {
		goto aN
	}
	cp = *(*float64)(unsafe.Add(a, uint32(aj)))
	cq = float64(0)
	J = base.F64_gt(cp, cq) | base.F64_lt(cp, cq)
u:
	if J == 0 {
		goto B
	}
	goto A
aN:
	aF = *(*float64)(unsafe.Add(a, uint32(aj)))
	if ay&-129 == 67 {
		dB = 0
		dC = *(*int32)(unsafe.Add(a, _consts[1]))
		dD = *(*int32)(unsafe.Add(a, uint32(dC+base.I32_trunc_sat_f64_u(aF))))
		J = base.B2i32(dD != dB)
		goto u
	}
	if ay == 4 {
		J = base.F64_ne(aF, float64(0))
		goto u
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto u
aa:
	if az == 0 {
		goto D
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fA
	ak = b + 240
	aA = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if aA != 1 {
		goto aO
	}
	cs = *(*float64)(unsafe.Add(a, uint32(ak)))
	ct = float64(0)
	K = base.F64_gt(cs, ct) | base.F64_lt(cs, ct)
v:
	if K != 0 {
		f = k
		goto b
	}
	goto D
aO:
	aH = *(*float64)(unsafe.Add(a, uint32(ak)))
	if aA&-129 == 67 {
		dJ = 0
		dK = *(*int32)(unsafe.Add(a, _consts[1]))
		dL = *(*int32)(unsafe.Add(a, uint32(dK+base.I32_trunc_sat_f64_u(aH))))
		K = base.B2i32(dL != dJ)
		goto v
	}
	if aA == 4 {
		K = base.F64_ne(aH, float64(0))
		goto v
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto v
ab:
	be = base.I32_wrap_i64(b2)
	if I&-129 != 67 {
		goto aP
	}
	if be&-129 == 67 {
		goto aQ
	}
aP:
	if I != be {
		goto g
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(cu) {
		f = k
		goto b
	}
	goto g
aQ:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	dM = Fn1850(m, b+224, b+208)
	a = m.M
	if dM != 0 {
		f = k
		goto b
	}
	goto g
ac:
	dR = Fn1760(m, bh, 37)
	a = m.M
	y = dR
	goto ad
E:
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fQ
	Fn1867(m, b+3072, b+112, 6248, 1063056)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3080)))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	U = gs
	N = d2
	goto p
ae:
	bq = 2
	if base.B2i32(b4 == 0) == 0 {
		goto aR
	}
	U = float64(1)
	N = bq
	goto p
af:
	cx = float64(0)
	goto ag
aR:
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fO
	am = b + 128
	aB = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aB != 1 {
		goto aS
	}
	cy = *(*float64)(unsafe.Add(a, uint32(am)))
	cz = float64(0)
	C = base.F64_gt(cy, cz) | base.F64_lt(cy, cz)
w:
	if C != 0 {
		goto E
	}
	if C != 0 {
		goto aT
	}
	cA = float64(1)
aU:
	U = cA
	N = bq
	goto p
aS:
	aI = *(*float64)(unsafe.Add(a, uint32(am)))
	if aB&-129 == 67 {
		dY = 0
		dZ = *(*int32)(unsafe.Add(a, _consts[1]))
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(aI))))
		C = base.B2i32(d0 != dY)
		goto w
	}
	if aB == 4 {
		C = base.F64_ne(aI, float64(0))
		goto w
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto w
aT:
	cA = float64(0)
	goto aU
ah:
	d7 = Fn1760(m, bt, 7)
	a = m.M
	P = d7
	goto ai
aj:
	bw = bu
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bx)
	goto aq
aH:
	eq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bB+eq)+32))
	if u == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = b9
		*(*int64)(unsafe.Add(a, uint32(h))) = b9
		goto j
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = u
		goto j
	}
	if u&4398046511104 != 0 {
		Fn1739(m, h, u)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto j
}
func Fn398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cv, b, cw, cx, Y, k, ay, x, az, aA, cy, o, r, cz, cA, cB int32
	var Z, cC, aB, aa, y, cD, cE, aC, cF, cG, cH, cI, aD, aE, ab, z int32
	var cJ, cK, cL, aF, cM, p, s, cN, cO, cP, ac, cQ, aG, ad, A, cR int32
	var cS, aH, cT, cU, cV, cW, B, cX, cY, aI, C, aJ, D, ae, aK, aL int32
	var cZ, aM, aN, aO, c0, E, aP, c1, aQ, aR, af, F, c2, c3, c4, c5 int32
	var G, c6, c7, aS, aT, H, ag, aU, aV, c8, aW, aX, aY, c9, da, db int32
	var dc, aZ, dd, a0, de, df, dg, dh, di, a1, dj, a2, dk, I, a3, a4 int32
	var ah, J, dl, dm, dn, do, t, dp, a5, K, a6, a7, dq, q, dr, ds int32
	var dt, du, a8, a9, ai, L, dv, dw, dx, u, N, ba, dy, bb, dz, aj int32
	var bc, bd, dA, dB, be, dC, dD, dE, bf, bg, ak, O, dF, dG, dH, v int32
	var P, bh, dI, bi, dJ, al, bj, bk, dK, dL, bl, dM, dN, bm, bn, am int32
	var Q, dO, dP, dQ, w, R, bo, dR, bp, dS, an, bq, br, dT, dU, bs int32
	var dV, dW, bt, dX, dY, dZ, d0, d1, d2, d3 int32
	var c, d4, d5, bu, ao, d6, d7, bv, bw, ap, bx, aq, by, bz, S, bA int64
	var bB, bC, d8, d9, ea, bD, ar, eb, ec, bE, bF, as, bG, at, bH, bI int64
	var T, bJ, bK, bL, ed, bM, ee, bN, bO, bP, bQ, l, ef, eg, bR, bS int64
	var bT, eh, ei, ej, n, ek, U, bU, au, bV, bW, bX, el, em, bY, en int64
	var eo, ep, eq, bZ, b0, b1, er, es, et, eu, b2, b3, b4, b5, b6, V int64
	var b7, h, b8, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var b9, eI, eJ, ca, cb, cc, cd, ce, W, cf, i, cg, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, ch, ci, cj, ck, cl, X, cm, cn, eT, eU, eV int64
	var eW, eX, co, cp, eY, eZ int64
	var e0, d, e1, cq, cr, cs, e2, av, aw, ax, ct, e3, j, e, f, g float64
	var cu, e4 float64
	_, _, _, _, _, _, _ = cA, cF, cI, cO, cT, cW, d1
	cv = m.G0
	b = cv - 6944
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cw-(b+800)) < 131073 {
		goto g
	}
	Fn390(m, b+800)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	e0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = base.I32_trunc_sat_f64_u(e0) << 4
	d = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[49])))
	k = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	switch ay {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	default:
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	if ay == 7 {
		goto R
	}
	cu = float64(0)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cu
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = co
	cp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	eY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = eZ
	Fn399(m, l0, b+16, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
b:
	m.G0 = b + 6944
	return
a:
	return
h:
	bt = 33030144
	if uint32(bt) <= uint32(b+2848) {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dX-(b+2848)) < 131073 {
		goto i
	}
	Fn390(m, b+2848)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
i:
	if uint32(bt) <= uint32(b+4896) {
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dZ-(b+4896)) < 131073 {
		goto j
	}
	Fn390(m, b+4896)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
j:
	*(*float64)(unsafe.Add(a, _consts[49])) = d
	d1 = 0
	*(*int64)(unsafe.Add(a, _consts[51])) = 6
	e4 = *(*float64)(unsafe.Add(a, _consts[52]))
	if 33030144 <= uint32(b+4896) {
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d2-(b+4896)) < 131073 {
		goto k
	}
	Fn390(m, b+4896)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
k:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(e4), int32(1))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = ct
	goto b
Q:
	if 33030144 <= uint32(b+4896) {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dg-(b+4896)) < 131073 {
		goto l
	}
	Fn390(m, b+4896)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
l:
	di = *(*int32)(unsafe.Add(a, _consts[53]))
	a1 = base.I32_trunc_sat_f64_u(d)
	if uint32(di) <= uint32(a1) {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, _consts[54]))
	n = *(*int64)(unsafe.Add(a, uint32(dj+a1<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto T
	}
	ax = base.F64_reinterpret_i64(n)
	au = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*float64)(unsafe.Add(a, uint32(l0))) = ax
	goto b
P:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	eh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	Fn399(m, b+624, b+64, b+48)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	Fn1756(m, b+32)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if 33030144 <= uint32(b+4896) {
		goto o
	}
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(da-(b+4896)) < 131073 {
		goto o
	}
	Fn390(m, b+4896)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
o:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	dc = *(*int32)(unsafe.Add(a, _consts[55]))
	aZ = base.I32_trunc_sat_f64_u(d)
	if uint32(dc) <= uint32(aZ) {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, _consts[56]))
	l = *(*int64)(unsafe.Add(a, uint32(dd+aZ<<3)))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = l
p:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	cr = float64(0)
	if base.F64_ne(d, cr) != 0 {
		goto V
	}
	cs = cr
W:
	*(*float64)(unsafe.Add(a, uint32(l0))) = cs
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
I:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	*(*float64)(unsafe.Add(a, uint32(l0))) = cq
	goto b
M:
	E = base.I32_trunc_sat_f64_u(d)
	aP = k + 4
	if uint32(aP) < 8193 {
		goto X
	}
	c1 = Fn1760(m, aP, 195)
	a = m.M
	G = c1
r:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = c7 + G
	*(*int32)(unsafe.Add(a, uint32(aS))) = k
	if k == c6 {
		goto Y
	}
	base.MemoryCopy(m, aS+4, E, k)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_convert_i32_u(G)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if E == 0 {
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(E+-8)))
	aT = int32(1) << (uint(base.I32_wrap_i64(bN)) % 32)
	H = E - aT
	ag = int32(int64(base.I32_wrap_i64(int64(uint64(bN)>>5))) + int64(aT))
	if 32768 < uint32(ag+4) {
		goto Z
	}
	aU = 32 - base.I32_clz(ag+3)
	aV = aU & 65535 << 2
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(H+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aU)&65535)%64))+-4))) = c8
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59]))) = H
aa:
	cq = e1
	bO = ee
	goto q
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto b
N:
	x = k << 1
	az = x + 4
	if uint32(az) < 8193 {
		goto ab
	}
	aA = 67
	cy = m.G0
	o = cy - 32
	m.G0 = o
	r = az
t:
	cz = *(*int32)(unsafe.Add(a, _consts[18]))
	if cz != 0 {
		goto ac
	}
	Fn1762(m)
	a = m.M
	goto t
c:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = cY + B
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	C = base.I32_trunc_sat_f64_u(d)
	if x == cX {
		goto ad
	}
	base.MemoryCopy(m, aI+4, C, x)
ad:
	if C == 0 {
		goto u
	}
	bM = *(*int64)(unsafe.Add(a, uint32(C+-8)))
	aJ = int32(1) << (uint(base.I32_wrap_i64(bM)) % 32)
	D = C - aJ
	ae = int32(int64(base.I32_wrap_i64(int64(uint64(bM)>>5))) + int64(aJ))
	if 32768 < uint32(ae+4) {
		goto ae
	}
	aK = 32 - base.I32_clz(ae+3)
	aL = aK & 65535 << 2
	cZ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aK)&65535)%64))+-4))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[59]))) = D
af:
	cq = base.F64_convert_i32_u(B)
	bO = 67
	goto q
ab:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+11)>>3))+uint32(_consts[60]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[22]))))
	ab = aD * 12
	z = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	if uint32(cJ) <= uint32(z) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23]))) = z + aE
	cK = *(*int32)(unsafe.Add(a, _consts[25]))
	cL = 67
	*(*uint8)(unsafe.Add(a, uint32(cK+int32(uint32(z)>>4)))) = uint8(cL)
	B = z
	goto c
ah:
	B = aC
	goto c
ai:
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = cG
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	d8 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(d8) >> 20)
	cH = *(*int32)(unsafe.Add(a, _consts[63]))
	cI = Fn1732(m, cH, 33561946, o)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = o + 32
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23]))) = y + aB
	cE = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(y)>>4)))) = uint8(aA)
	aC = y
	goto v
ac:
	cA = 0
	d4 = *(*int64)(unsafe.Add(a, _consts[64]))
	d5 = *(*int64)(unsafe.Add(a, _consts[65]))
	bu = d4 + d5
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	d6 = *(*int64)(unsafe.Add(a, _consts[67]))
	if d6 < 51 {
		aq = ao
		goto ak
	}
	d7 = *(*int64)(unsafe.Add(a, _consts[68]))
	bv = d7 << 1
	bw = 134217728
	if bv < bw {
		goto al
	}
	ap = bw
am:
	if ao < ap {
		goto an
	}
	bx = ao
ao:
	aq = bx
ak:
	by = 134217728
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(bz) < uint64(by) {
		goto ap
	}
	S = 0
aq:
	bA = 1048576
	if uint64(bA) < uint64(S) {
		goto ar
	}
	bB = bA
as:
	if uint64(S) < uint64(aq) {
		goto at
	}
	bC = aq
au:
	if bu < bC {
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, bu)
	a = m.M
av:
	if uint32(r) < 8193 {
		goto aw
	}
	cB = Fn1782(m, r, aA)
	a = m.M
	aC = cB
	goto v
al:
	ap = bv
	goto am
an:
	bx = ap
	goto ao
ap:
	S = int64(uint64(by-bz) >> 2)
	goto aq
ar:
	bB = S
	goto as
at:
	bC = bB
	goto au
aw:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[60]))))
	cC = Fn1780(m, Z)
	a = m.M
	if cC == 0 {
		goto ai
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[22]))))
	aa = Z * 12
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	if uint32(cD) <= uint32(y) {
		r = aB
		goto t
	}
	goto aj
ag:
	aF = 67
	cM = m.G0
	p = cM - 32
	m.G0 = p
	s = aE
w:
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	if cN != 0 {
		goto ax
	}
	Fn1762(m)
	a = m.M
	goto w
ay:
	B = aH
	goto c
az:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = cU
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	ed = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(ed) >> 20)
	cV = *(*int32)(unsafe.Add(a, _consts[63]))
	cW = Fn1732(m, cV, 33561946, p)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = p + 32
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23]))) = A + aG
	cS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(A)>>4)))) = uint8(aF)
	aH = A
	goto x
ax:
	cO = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[64]))
	ea = *(*int64)(unsafe.Add(a, _consts[65]))
	bD = d9 + ea
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	eb = *(*int64)(unsafe.Add(a, _consts[67]))
	if eb < 51 {
		at = ar
		goto aB
	}
	ec = *(*int64)(unsafe.Add(a, _consts[68]))
	bE = ec << 1
	bF = 134217728
	if bE < bF {
		goto aC
	}
	as = bF
aD:
	if ar < as {
		goto aE
	}
	bG = ar
aF:
	at = bG
aB:
	bH = 134217728
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(bI) < uint64(bH) {
		goto aG
	}
	T = 0
aH:
	bJ = 1048576
	if uint64(bJ) < uint64(T) {
		goto aI
	}
	bK = bJ
aJ:
	if uint64(T) < uint64(at) {
		goto aK
	}
	bL = at
aL:
	if bD < bL {
		goto aM
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, bD)
	a = m.M
aM:
	if uint32(s) < 8193 {
		goto aN
	}
	cP = Fn1782(m, s, aF)
	a = m.M
	aH = cP
	goto x
aC:
	as = bE
	goto aD
aE:
	bG = as
	goto aF
aG:
	T = int64(uint64(bH-bI) >> 2)
	goto aH
aI:
	bK = T
	goto aJ
aK:
	bL = bK
	goto aL
aN:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[60]))))
	cQ = Fn1780(m, ac)
	a = m.M
	if cQ == 0 {
		goto az
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[22]))))
	ad = ac * 12
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	cR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	if uint32(cR) <= uint32(A) {
		s = aG
		goto w
	}
	goto aA
u:
	goto af
ae:
	aM = 16
	aN = 32 - base.I32_clz(int32(uint32(ae+65543)>>(uint(aM)%32))+-1)
	aO = aN & 65535 << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aN)&65535)%64))<<(uint(aM)%32)+-4))) = c0
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[69]))) = D
	goto u
X:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+11)>>3))+uint32(_consts[60]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[22]))))
	af = aQ * 12
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	c2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	if !(uint32(c2) <= uint32(F)) {
		*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23]))) = F + aR
		c3 = *(*int32)(unsafe.Add(a, _consts[25]))
		c4 = 195
		*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(F)>>4)))) = uint8(c4)
		G = F
		goto r
	}
	c5 = Fn1760(m, aR, 195)
	a = m.M
	G = c5
	goto r
s:
	goto aa
Z:
	aW = 16
	aX = 32 - base.I32_clz(int32(uint32(ag+65543)>>(uint(aW)%32))+-1)
	aY = aX & 65535 << 2
	c9 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(H+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(aX)&65535)%64))<<(uint(aW)%32)+-4))) = c9
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69]))) = H
	goto s
V:
	cs = float64(1)
	goto W
U:
	if l&4398046511104 != 0 {
		a0 = b + 2848
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
aO:
	dk = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[22]))))
	ah = a3 * 12
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	dl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	if uint32(dl) <= uint32(J) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23]))) = J + a4
	dm = *(*int32)(unsafe.Add(a, _consts[25]))
	dn = 72
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(J)>>4)))) = uint8(dn)
	t = J
aQ:
	dp = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	K = a5 + t
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	a6 = t + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(K))) = dk
	base.MemoryFill(m, a5+a6, int32(0), int32(32))
	a7 = I + t
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bV = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bV
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	el = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	ct = base.F64_convert_i32_u(t)
	Fn400(m, b+768, b+464, b+448)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	em = *(*int64)(unsafe.Add(a, uint32(b)+776))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bY
	if em != bY {
		goto aR
	}
	if base.F64_lt(j, e3) != 0 {
		goto z
	}
	goto h
A:
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto aO
	}
	ax = aw
	au = bU
	goto n
B:
	if base.I32_wrap_i64(U) != 0 {
		ax = av
		au = U
		goto n
	}
	aw = av
	bU = U
	goto A
aS:
	av = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	U = int64(uint64(n)>>43) & 255
	goto B
m:
	aw = float64(0)
	bU = 0
	goto A
T:
	if n&4398046511104 == 0 {
		goto aS
	}
	a2 = b + 2848
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	av = e2
	U = ek
	goto B
aP:
	do = Fn1760(m, a4, 72)
	a = m.M
	t = do
	goto aQ
z:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ct
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if dt == 0 {
		goto aT
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	Fn1867(m, b+720, b+400, 63720, 1050376)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = j
	er = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = es
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[22]))))
	ai = q * 12
	L = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	dv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	if uint32(dv) <= uint32(L) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23]))) = L + a9
	dw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dw+int32(uint32(L)>>4)))) = uint8(a8)
	u = L
aV:
	N = I + u
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	et = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eu
	ba = b + 384
	e = *(*float64)(unsafe.Add(a, uint32(ba)))
	b2 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	b3 = b2 + -1
	if 3 < uint64(b3) {
		goto d
	}
	switch base.I32_wrap_i64(b3) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aW
	}
	b4 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b4) {
		goto aX
	}
	b5 = b4
aY:
	V = b5
C:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	be = dB + u
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	if V == 0 {
		goto aZ
	}
	b7 = V
a0:
	*(*int64)(unsafe.Add(a, uint32(be+dA)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	ev = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ex
	Fn579(m, b+656, b+368, b+352, b+336, b+320)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	Fn400(m, b+640, b+304, b+288)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eH
	Fn1159(m, b+752, b+272, b+256, b+240)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	j = base.F64_add(j, float64(1))
	goto y
aR:
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	dr = Fn1862(m, b+432, b+416)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != -1 {
		goto h
	}
	goto z
aT:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = j
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[22]))))
	ak = q * 12
	O = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	if uint32(dF) <= uint32(O) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23]))) = O + bg
	dG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(O)>>4)))) = uint8(bf)
	v = O
a2:
	P = I + v
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	eI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	bh = b + 224
	f = *(*float64)(unsafe.Add(a, uint32(bh)))
	ca = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cb = ca + -1
	if 3 < uint64(cb) {
		goto e
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto a3
	}
	cc = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(cc) {
		goto a4
	}
	cd = cc
a5:
	W = cd
D:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = dL + v
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if W == 0 {
		goto a6
	}
	cf = W
a7:
	*(*int64)(unsafe.Add(a, uint32(bl+dK)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	eK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eM
	Fn579(m, b+704, b+208, b+192, b+176, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eQ
	Fn400(m, b+688, b+144, b+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bm = 72
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[22]))))
	am = q * 12
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[23])))
	dO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[24])))
	if uint32(dO) <= uint32(Q) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[23]))) = Q + bn
	dP = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(Q)>>4)))) = uint8(bm)
	w = Q
a9:
	R = I + w
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	eR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eS
	bo = b + 112
	g = *(*float64)(unsafe.Add(a, uint32(bo)))
	ch = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	ci = ch + -1
	if 3 < uint64(ci) {
		goto f
	}
	switch base.I32_wrap_i64(ci) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ba
	}
	cj = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cj) {
		goto bb
	}
	ck = cj
bc:
	X = ck
E:
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = dU + w
	*(*int32)(unsafe.Add(a, uint32(bs))) = 1
	if X == 0 {
		goto bd
	}
	cm = X
be:
	*(*int64)(unsafe.Add(a, uint32(bs+dT)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(w)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	eT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	Fn804(m, b+4896, b+96, b+80)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eX
	j = base.F64_add(j, float64(1))
	goto y
aU:
	dx = Fn1760(m, a9, a8)
	a = m.M
	u = dx
	goto aV
d:
	V = b2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto C
aW:
	if base.F64_ge(e, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
bf:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bd = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bg:
	V = base.I64_extend_i32_u(bd) | -2212217395085312
	goto C
aX:
	b5 = 9221120237041090560
	goto aY
F:
	dy = 0
	bb = Fn1738(m, dy, 4)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = bb + dz
	b6 = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aj))) = base.F64_lt(e, float64(0))
	if uint64(b6) < 4294967296 {
		goto bh
	}
	bc = 2
bi:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bc
	bd = bb
	goto bg
bh:
	bc = 1
	goto bi
aZ:
	b7 = -2243003720663040
	goto a0
a1:
	dH = Fn1760(m, bg, bf)
	a = m.M
	v = dH
	goto a2
e:
	W = ca<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto D
a3:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bj
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
bj:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bk:
	W = base.I64_extend_i32_u(bk) | -2212217395085312
	goto D
a4:
	cd = 9221120237041090560
	goto a5
G:
	dI = 0
	bi = Fn1738(m, dI, 4)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, _consts[1]))
	al = bi + dJ
	ce = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(f, float64(0))
	if uint64(ce) < 4294967296 {
		goto bl
	}
	bj = 2
bm:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bj
	bk = bi
	goto bk
bl:
	bj = 1
	goto bm
a6:
	cf = -2243003720663040
	goto a7
a8:
	dQ = Fn1760(m, bn, bm)
	a = m.M
	w = dQ
	goto a9
f:
	X = ch<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto E
ba:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bn
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
bn:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	br = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bo:
	X = base.I64_extend_i32_u(br) | -2212217395085312
	goto E
bb:
	ck = 9221120237041090560
	goto bc
H:
	dR = 0
	bp = Fn1738(m, dR, 4)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	an = bp + dS
	cl = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(an))) = base.F64_lt(g, float64(0))
	if uint64(cl) < 4294967296 {
		goto bp
	}
	bq = 2
bq:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bq
	br = bp
	goto bo
bp:
	bq = 1
	goto bq
bd:
	cm = -2243003720663040
	goto be
R:
	cu = float64(1)
	goto S
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, d, r, e, s, t int32
	var u int32
	var v, w, x float64
	var y, f, g int64
	_ = n
	h = m.G0
	b = h - 4128
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+32) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+32)) < 131073 {
		goto b
	}
	Fn390(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(c) <= uint32(b+2080) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+2080)) < 131073 {
		goto c
	}
	Fn390(m, b+2080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*float64)(unsafe.Add(a, _consts[49])) = v
	*(*int64)(unsafe.Add(a, _consts[51])) = 6
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.B2i32(33030144 <= uint32(b+2080))
	if 33030144 <= uint32(b+2080) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+2080)) < 131073 {
		goto d
	}
	Fn390(m, b+2080)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + base.I32_trunc_sat_f64_u(w)
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[70])) = r
	if y == 195 {
		goto f
	}
	e = 5
g:
	*(*int32)(unsafe.Add(a, _consts[71])) = e
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(d + 4)
	x = *(*float64)(unsafe.Add(a, _consts[73]))
	if 33030144 <= uint32(b+2080) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2080)) < 131073 {
		goto e
	}
	Fn390(m, b+2080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(x), int32(2))
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn398(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 4128
		return
	}
a:
	return
f:
	e = 4
	goto g
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, aU, b, P, Q, l, c, n, o, R, aV, aW, aX, aY, aZ, a0 int32
	var S, a1, a2, T, U, D, x, a3, a4, a5, a6, e, a7, V, y, W int32
	var a8, f, X, k, a9, ba, bb, bc, bd, be, bf, Y, Z, E, z, bg int32
	var bh, bi, v, A, aa, bj, ab, bk, F, ac, ad, bl, bm, ae, bn, bo int32
	var af, ag, ah, bp, bq, ai, G, H, w, aj, br, bs, ak, bt, al, bu int32
	var am, an, i, j, g, h, ao, bv, bw, bx, ap, by, aq, I, bz, bA int32
	var bB, ar, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, as, at int32
	var J, au, av, bO, K, bP, bQ, bR, bS, bT int32
	var d, L, bU, aw, bV, bW, bX, bY, bZ, b0, ax, s, b1, b2, b3, ay int64
	var b4, b5, b6, b7, b8, b9, az, aA, ca, cb, aB, cc, cd, ce, cf, cg int64
	var ch, ci, aC, cj, ck, cl, aD, aE, aF, aG, aH, B, aI, aJ, cm, cn int64
	var co, cp, cq, N, aK, q, cr, cs, ct, cu, r, O, cv, cw, aL, cx int64
	var cy, aM, cz, cA, cB, aN, aO, C, cC, cD, aP, aQ, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, aR, aS, cM, cN, cO, aT int64
	var cP, cQ, cR, t, cS, p, cT, cU, cV float64
	_, _, _, _, _ = bo, bq, br, bC, bK
	u = 0
	aU = m.G0
	b = aU - 5040
	m.G0 = b
	P = 33030144
	Q = -1
	l = u
	c = u
	n = u
	o = u
	R = u
r:
	if Q == 1 {
		i = l
		j = c
		g = n
		h = o
		ao = R
		goto f
	}
	if uint32(P) <= uint32(b+896) {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+896)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	Fn390(m, b+896)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bU
	if L == 1 {
		goto s
	}
	if base.I32_wrap_i64(L) == 1 {
		goto h
	}
t:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if aw == 1 {
		goto u
	}
	if base.I32_wrap_i64(aw) == 1 {
		goto i
	}
v:
	S = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = S
	if a1 == S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	Fn389(m, b+656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, _consts[79])) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, _consts[80])) = b2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	T = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[22]))))
	D = T * 12
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	if uint32(a3) <= uint32(x) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23]))) = x + U
	a4 = *(*int32)(unsafe.Add(a, _consts[25]))
	a5 = 72
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(x)>>4)))) = uint8(a5)
	e = x
y:
	a7 = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	y = V + e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	W = e + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, V+W, int32(0), int32(32))
	a8 = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f+e))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(e)
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	k = b + 840
	t = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = t
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ay
	if b3 != ay {
		goto A
	}
	if base.F64_lt(t, cR) != 0 {
		goto j
	}
B:
	bo = 0
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	ag = af + 1
	*(*int32)(unsafe.Add(a, _consts[45])) = ag
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	ah = b + 760
	bp = *(*int32)(unsafe.Add(a, _consts[81]))
	if af < bp {
		al = ag
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	bq = 0
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	if ai <= G {
		aj = G
		goto C
	}
	H = G
D:
	if H != 0 {
		goto E
	}
	w = 8
F:
	if w < ai {
		H = w
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = w
	aj = w
C:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[82]))
	ak = Fn386(m, bs, aj*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[82])) = ak
	if ak != 0 {
		goto G
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 5040
	return
b:
	goto H
a:
	bN = int32(m.ExcTag)
	cO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bN == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
f:
	if ao != 0 {
		goto K
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(P) <= uint32(b+2976) {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bv-(b+2976)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	Fn390(m, b+2976)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
l:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	bx = *(*int32)(unsafe.Add(a, _consts[55]))
	ap = base.I32_trunc_sat_f64_u(cU)
	if uint32(bx) <= uint32(ap) {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, _consts[56]))
	q = *(*int64)(unsafe.Add(a, uint32(by+ap<<3)))
	if q == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(q) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = q
n:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cs
m:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	I = g + h
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if bz == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bA == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = *(*int64)(unsafe.Add(a, uint32(g+bB)))
	if r == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
d:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cy
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF != 0 {
		goto N
	}
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	cz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cz
	Fn1040(m, b+832, b+152, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
N:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn990(m, b+552, b+136, b+120, b+104)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	cE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn954(m, b+800, b+88, b+72, b+56)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn396(m, b+504, b+40)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bL + -1
	cK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cL
O:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	cM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	Fn397(m, b+448, b+24, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	Fn437(m, b+736)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
s:
	cP = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(cP, float64(-2)) != 0 {
		goto t
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	bV = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	Fn1867(m, b+864, b+424, 64680, 1051384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	Fn1170(m, b+720, b+408, b+392)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	Fn392(m, b+672, b+376, b+360)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
u:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(cQ, float64(-1)) != 0 {
		goto v
	}
	goto i
x:
	a6 = Fn1760(m, U, 72)
	a = m.M
	e = a6
	goto y
j:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b9
	cS = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bb = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cS))+12))
	if bb == 0 {
		goto P
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	Fn1867(m, b+816, b+312, 63720, 1051456)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	Fn398(m, b+768, b+296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	Fn1159(m, b+864, b+280, b+264, b+248)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
Q:
	t = base.F64_add(t, float64(1))
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	a9 = Fn1862(m, b+344, b+328)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != -1 {
		goto B
	}
	goto j
P:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	Fn398(m, b+816, b+232)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	Y = 72
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[22]))))
	E = X * 12
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	if uint32(bg) <= uint32(z) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23]))) = z + Z
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(z)>>4)))) = uint8(Y)
	v = z
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	A = f + v
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	aa = b + 216
	p = *(*float64)(unsafe.Add(a, uint32(aa)))
	aD = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto e
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto T
	}
	aF = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aF) {
		goto U
	}
	aG = aF
V:
	B = aG
o:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bm + v
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	if B == 0 {
		goto W
	}
	aI = B
X:
	*(*int64)(unsafe.Add(a, uint32(ae+bl)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(v)
	cm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn804(m, b+640, b+200, b+184)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cq
	goto Q
R:
	bi = Fn1760(m, Z, Y)
	a = m.M
	v = bi
	goto S
e:
	B = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto o
T:
	if base.F64_ge(p, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto e
	}
Y:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
Z:
	B = base.I64_extend_i32_u(ad) | -2212217395085312
	goto o
U:
	aG = 9221120237041090560
	goto V
p:
	bj = 0
	ab = Fn1738(m, bj, 4)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	F = ab + bk
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(p, float64(0))
	if uint64(aH) < 4294967296 {
		goto aa
	}
	ac = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ac
	ad = ab
	goto Z
aa:
	ac = 1
	goto ab
W:
	aI = -2243003720663040
	goto X
k:
	bu = *(*int32)(unsafe.Add(a, _consts[82]))
	am = bu + al*164 + -164
	an = b + 444
	if an == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	i = k
	j = ah
	g = f
	h = e
	ao = 0
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, _consts[45]))
	al = bt
	goto k
E:
	w = H << 1
	goto F
ac:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	goto d
K:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bD + -1
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	cV = *(*float64)(unsafe.Add(a, uint32(b)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cV
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
	cv = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	Fn439(m, b+480, b+168)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto O
L:
	if q&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
		aq = b + 2960
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto n
M:
	if r&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = h
		ar = b + 584
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto d
I:
	as = int32(cO)
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	au = b + 444
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av == 0 {
		goto q
	}
	if au == 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if bO == au {
		goto ad
	}
	K = 0
ae:
	if K != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
		Q = K
		l = bR
		c = bS
		n = bQ
		o = bP
		R = at
		goto r
	}
	Fn22(m, J, at)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	K = av
	goto ae
}
func Fn578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, y, bE, bF, bG, p, bH, bI, af, bJ, bK, ag, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, aB, bT, aC, bU int64
	var bV, b, ah, aD, C, bW, e, bX, aE, aF, c, h, P, ai, aG, aH int32
	var aI, aJ, aK, aL, D, t, aM, aN, aO, aj, f, bY, aP, aQ, Q, R int32
	var aR, aS, aT, bZ, aU, aV, aW, aX, i, aY, b0, aZ, a0, ak, z, al int32
	var a1, b1, E, a2, a3, b2, F, a4, a5, b3, am, S, a6, a7, an, g int32
	var G, ao, b4, a8, H, a9, ba, bb, ap, I, bc, bd, T, be, l, bf int32
	var U, b5, b6, bg, b7, b8, bh, b9, ca, bi, cb, cc int32
	var cd, A, u, V, j, J, bj, q, v, aq, K, ar, W, L, N, w float64
	var bk, X, as, r, at, n, bl, bm, au, B, av, aw, bn, ax, o, s float64
	var bo, ay, O, bp, az, bq, k, br, bs, bt, Y, Z, aa, ab, ac, ad float64
	var ae, ce, cf, bu, bv, bw, cg, ch, bx, by, bz, bA, aA, bB, x, bC float64
	var ci, bD float64
	d = 0
	bV = m.G0
	b = bV - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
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
	cd = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = base.I32_trunc_sat_f64_u(cd)
	aD = 2147483647
	if uint32(ah) < uint32(aD) {
		goto x
	}
	C = aD
y:
	bW = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	A = base.F64_add(base.F64_convert_i32_u(C), base.F64_convert_i32_s(bX))
	if base.F64_gt(A, float64(-2.147483649e+09)) == bW {
		goto p
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto p
	}
	c = base.I32_trunc_sat_f64_s(A)
z:
	h = e + C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch P + -43 {
	case 0, 2:
		goto A
	default:
	}
	J = math.Float64frombits(uint64(0x7ff8000000000000))
	t = C + 4
	if c < t {
		f = t
		q = J
		goto b
	}
	if uint32((P+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aM+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aN+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aO+-58)&255) < 246 {
		f = t
		q = J
		goto b
	}
	aj = -48
	bj = float64(10)
	f = t
	q = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(P*10+-480), base.F64_convert_i32_u(aM+aj)), bj), base.F64_convert_i32_u(aN+aj)), bj), base.F64_convert_i32_u(aO+aj))
b:
	if c <= f {
		v = float64(0)
		goto B
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	v = base.F64_convert_i32_u(bY)
B:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto q
	}
	Q = base.I32_trunc_sat_f64_s(v)
C:
	switch Q + -45 {
	case 0, 2:
		goto D
	default:
		i = f
		L = float64(0)
		N = float64(1)
	}
r:
	aY = i + 1
	if c <= aY {
		w = float64(0)
		goto E
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+i)+4)))
	w = base.F64_convert_i32_u(b0)
E:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ak = base.I32_trunc_sat_f64_s(w)
F:
	z = e + i
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if ak&-33 == 84 {
		goto t
	}
	if base.B2i32(ak == 32)&base.B2i32(uint32((al+-48)&255) < 10) != 0 {
		goto t
	}
	if Q == 47 {
		goto G
	}
	bk = float64(0)
H:
	X = float64(0)
	U = i
	Y = X
	Z = bk
	aa = X
	ab = X
	ac = X
h:
	if base.F64_gt(N, float64(31)) != 0 {
		goto f
	}
	if base.F64_lt(N, float64(1)) != 0 {
		goto f
	}
	if base.F64_gt(L, float64(11)) != 0 {
		goto f
	}
	if base.F64_lt(L, float64(0)) != 0 {
		goto f
	}
	if U == c {
		goto I
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
c:
	m.G0 = b + 368
	return
p:
	if base.F64_lt(A, float64(0)) != 0 {
		goto J
	}
	aE = 2147483647
K:
	if base.F64_ne(A, A) != 0 {
		goto L
	}
	aF = aE
M:
	c = aF
	goto z
x:
	C = ah
	goto y
J:
	aE = -2147483648
	goto K
L:
	aF = 0
	goto M
A:
	u = math.Float64frombits(uint64(0x7ff8000000000000))
	ai = C + 7
	if c < ai {
		j = u
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if uint32((aG+-58)&255) < 246 {
		j = u
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if uint32((aH+-58)&255) < 246 {
		j = u
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if uint32((aI+-58)&255) < 246 {
		j = u
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32((aJ+-58)&255) < 246 {
		j = u
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if uint32((aK+-58)&255) < 246 {
		j = u
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if uint32((aL+-58)&255) < 246 {
		j = u
		goto d
	}
	D = -48
	V = float64(10)
	j = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_convert_i32_u(aG*10+-480), base.F64_convert_i32_u(aH+D)), V), base.F64_convert_i32_u(aI+D)), V), base.F64_convert_i32_u(aJ+D)), V), base.F64_convert_i32_u(aK+D)), V), base.F64_convert_i32_u(aL+D))
d:
	if P != 45 {
		f = ai
		q = j
		goto b
	}
	if base.F64_ne(j, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto c
	}
	f = ai
	q = base.F64_neg(j)
	goto b
q:
	if base.F64_lt(v, float64(0)) != 0 {
		goto N
	}
	aP = 2147483647
O:
	if base.F64_ne(v, v) != 0 {
		goto P
	}
	aQ = aP
Q:
	Q = aQ
	goto C
N:
	aP = -2147483648
	goto O
P:
	aQ = 0
	goto Q
D:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	R = f + 3
	if c < R {
		K = aq
		goto i
	}
	aR = e + f
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+5))))
	if uint32((aS+-58)&255) < 246 {
		K = aq
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+6))))
	if uint32((aT+-58)&255) < 246 {
		K = aq
		goto i
	}
	K = base.F64_add(base.F64_add(base.F64_convert_i32_u(aS*10+-480), base.F64_convert_i32_u(aT+-48)), float64(-1))
i:
	if c <= R {
		goto u
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+R)+4)))
	if Q != bZ {
		goto u
	}
	ar = math.Float64frombits(uint64(0x7ff8000000000000))
	aU = f + 6
	if uint32(c) < uint32(aU) {
		W = ar
		goto j
	}
	aV = e + f
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if uint32((aW+-58)&255) < 246 {
		W = ar
		goto j
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if uint32((aX+-58)&255) < 246 {
		W = ar
		goto j
	}
	W = base.F64_add(base.F64_convert_i32_u(aW*10+-480), base.F64_convert_i32_u(aX+-48))
j:
	i = aU
	L = K
	N = W
	goto r
u:
	i = R
	L = K
	N = float64(1)
	goto r
s:
	if base.F64_lt(w, float64(0)) != 0 {
		goto R
	}
	aZ = 2147483647
S:
	if base.F64_ne(w, w) != 0 {
		goto T
	}
	a0 = aZ
U:
	ak = a0
	goto F
R:
	aZ = -2147483648
	goto S
T:
	a0 = 0
	goto U
t:
	as = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < i+3 {
		r = as
		goto k
	}
	if uint32((al+-58)&255) < 246 {
		r = as
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY)+5)))
	if uint32((a1+-58)&255) < 246 {
		r = as
		goto k
	}
	r = base.F64_add(base.F64_convert_i32_u(al*10+-480), base.F64_convert_i32_u(a1+-48))
k:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+7)))
	if b1 == 58 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
G:
	bk = float64(1)
	goto H
V:
	at = math.Float64frombits(uint64(0x7ff8000000000000))
	E = i + 6
	if c < E {
		n = at
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if uint32((a2+-58)&255) < 246 {
		n = at
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if uint32((a3+-58)&255) < 246 {
		n = at
		goto l
	}
	n = base.F64_add(base.F64_convert_i32_u(a2*10+-480), base.F64_convert_i32_u(a3+-48))
l:
	if E < c {
		goto W
	}
	bl = float64(0)
	g = E
	o = bl
	s = bl
g:
	if base.F64_gt(r, float64(24)) != 0 {
		goto m
	}
	if base.F64_gt(n, float64(59)) != 0 {
		goto m
	}
	if base.F64_gt(o, float64(59)) != 0 {
		goto m
	}
	if base.F64_eq(r, float64(24))&base.F64_gt(base.F64_add(base.F64_add(n, o), s), float64(0)) == 0 {
		goto X
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
W:
	bm = float64(0)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+E)+4)))
	if b2&255 != 58 {
		g = E
		o = bm
		s = bm
		goto g
	}
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	F = i + 9
	if uint32(c) < uint32(F) {
		B = au
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z+11))))
	if uint32((a4+-58)&255) < 246 {
		B = au
		goto n
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z+12))))
	if uint32((a5+-58)&255) < 246 {
		B = au
		goto n
	}
	B = base.F64_add(base.F64_convert_i32_u(a4*10+-480), base.F64_convert_i32_u(a5+-48))
n:
	if !(uint32(F) < uint32(c)) {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+F)+4)))
	if b3&255 != 46 {
		g = F
		o = B
		s = float64(0)
		goto g
	}
	am = i + 10
	if uint32(c) <= uint32(am) {
		goto Y
	}
	S = am
	av = float64(0)
	aw = float64(100)
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+S+4))))
	if uint32((a6+-58)&255) < 246 {
		an = S
		ax = av
		goto aa
	}
	bn = base.F64_add(base.F64_mul(base.F64_convert_i32_u(a6+-48), aw), av)
	a7 = S + 1
	if c != a7 {
		S = a7
		av = bn
		aw = base.F64_div(aw, float64(10))
		goto Z
	}
	an = c
	ax = bn
aa:
	if an != am {
		goto ab
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	g = an
	o = B
	s = base.F64_floor(ax)
	goto g
X:
	G = e + g
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	b4 = base.B2i32(c <= g)
	if c <= g {
		goto v
	}
	if ao&-33&255 != 90 {
		goto v
	}
	bf = g + 1
	bt = n
ac:
	U = bf
	Y = r
	Z = float64(0)
	aa = bt
	ab = o
	ac = s
	goto h
v:
	bo = float64(1)
	if b4 != 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	a8 = ao & 255
	if base.B2i32(a8 == 43)|base.B2i32(a8 == 45) == 0 {
		U = g
		Y = r
		Z = bo
		aa = n
		ab = o
		ac = s
		goto h
	}
	ay = math.Float64frombits(uint64(0x7ff8000000000000))
	H = g + 3
	if c < H {
		O = ay
		goto o
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	if uint32((a9+-58)&255) < 246 {
		O = ay
		goto o
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	if uint32((ba+-58)&255) < 246 {
		O = ay
		goto o
	}
	O = base.F64_add(base.F64_convert_i32_u(a9*10+-480), base.F64_convert_i32_u(ba+-48))
o:
	bp = float64(0)
	if c <= H {
		l = H
		k = bp
		goto a
	}
	bb = e + H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if ap != 58 {
		goto ad
	}
	az = math.Float64frombits(uint64(0x7ff8000000000000))
	I = g + 6
	if c < I {
		l = I
		k = az
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if uint32((bc+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G+9))))
	if uint32((bd+-58)&255) < 246 {
		l = I
		k = az
		goto a
	}
	l = I
	k = base.F64_add(base.F64_convert_i32_u(bc*10+-480), base.F64_convert_i32_u(bd+-48))
a:
	if base.F64_gt(O, float64(23)) != 0 {
		goto ae
	}
	if base.F64_gt(k, float64(59)) == 0 {
		goto af
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto c
ad:
	if 9 < uint32((ap+-48)&255) {
		l = H
		k = bp
		goto a
	}
	bq = math.Float64frombits(uint64(0x7ff8000000000000))
	T = g + 5
	if c < T {
		l = T
		k = bq
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+5)))
	if uint32((be+-58)&255) < 246 {
		l = T
		k = bq
		goto a
	}
	l = T
	k = base.F64_add(base.F64_convert_i32_u(ap*10+-480), base.F64_convert_i32_u(be+-48))
	goto a
af:
	br = base.F64_add(base.F64_mul(O, float64(60)), k)
	if ao&255 == 43 {
		goto ag
	}
	bs = br
ah:
	bf = l
	bt = base.F64_add(n, bs)
	goto ac
ag:
	bs = base.F64_neg(br)
	goto ah
I:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = N
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	bE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	Fn574(m, b+352, b+192, b+176, b+160)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	bH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	ad = *(*float64)(unsafe.Add(a, uint32(b)+352))
	af = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn970(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bg = 1
	if base.I32_wrap_i64(af) != bg {
		bh = bg
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	if af != 1 {
		goto aj
	}
	bu = ad
	bv = ad
ak:
	bw = base.F64_sub(bv, bu)
	bh = base.F64_ne(bw, bw)
ai:
	if base.I32_wrap_i64(ag) != 1 {
		bi = 1
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	if ag != 1 {
		goto am
	}
	bx = ae
	by = ae
an:
	bz = base.F64_sub(by, bx)
	bi = base.F64_ne(bz, bz)
al:
	bA = math.Float64frombits(uint64(0x7ff8000000000000))
	if bi|bh != 0 {
		x = bA
		goto w
	}
	aA = base.F64_add(base.F64_mul(ad, float64(8.64e+07)), ae)
	bB = base.F64_sub(aA, aA)
	if base.F64_ne(bB, bB) != 0 {
		x = bA
		goto w
	}
	x = aA
w:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto ao
	}
	bC = base.F64_sub(x, x)
	if base.F64_eq(bC, bC) != 0 {
		goto ap
	}
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = bD
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	bT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn841(m, l0, b)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		goto c
	}
e:
	return
aj:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Fn489(m, b+352, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	ce = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn489(m, b+336, b+64)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bu = cf
	bv = ce
	goto ak
am:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	Fn489(m, b+352, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	cg = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn489(m, b+336, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+336))
	bx = ch
	by = cg
	goto an
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = x
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	bU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn841(m, l0, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto e
	}
	goto c
ap:
	ci = Fn1753(m, x, 0)
	a = m.M
	bD = base.F64_sub(x, ci)
	goto aq
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, P, H, g, aC, aD, aE, aF, aG, Q, aH, aI, aJ, R, S, aK int64
	var aL, T, aM, aN, U, aO, aP, aQ, q, aR, V, aS, aT, aU, i, W int64
	var aV, aW, aX, X, aY, aZ, a0, a1, r, a2, a3, Y, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, Z, bp, bq, br, bs, bt, aa, bu, bv, ab, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, ac, bJ, bK, bL, bM, bN, ad, bO int64
	var bP, bQ, bR, s, ae, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, t int64
	var cd, b, ce, I, cf, af, cg, ch, ci, ag, ah, cj, ai, u, ck, v int32
	var w, aj, o, ak, al, p, J, cl, K, L, cm, am, an, cn, co, cp int32
	var cq, x, y, cr, ao, j, e, cs, ct, cu, cv, ap, k, cw, cx, cy int32
	var aq, cz, cA, cB, cC, ar, z, cD, cE, cF, cG, as, A, cH, at, N int32
	var cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, au, B, cR, C, h, av, cS, l, O, aw, ax, D, ay, az, f float64
	var E, cT, F, d, cU, cV, aA, n, cW, cX, aB, G float64
	_ = cv
	c = 0
	cd = m.G0
	b = cd - 1040
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce != 0 {
		goto u
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
u:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto k
	}
	if H != 7 {
		goto v
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cQ) == 0 {
		goto k
	}
v:
	I = base.I32_wrap_i64(H)
	if uint32(I+-1) < 2 {
		goto l
	}
	if I == 195 {
		goto l
	}
	if I != 67 {
		goto w
	}
l:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	Fn896(m, b+992, b+704, b+688, b+672)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
x:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aG
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Q
	au = *(*float64)(unsafe.Add(a, uint32(b)+976))
	af = base.I32_wrap_i64(Q)
	if af != 72 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+base.I32_trunc_sat_f64_u(au))))
	f = base.F64_convert_i32_u(ch)
b:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cp != 6 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = f
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	aO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	Fn513(m, b+1024, b+592, b+576)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	q = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if base.I32_wrap_i64(q) != 72 {
		goto e
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+984)))
	if aR != 72 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = base.I32_trunc_sat_f64_u(E)
	cr = *(*int32)(unsafe.Add(a, uint32(x+y)+12))
	if cr != 0 {
		goto e
	}
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	cT = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ao = base.I32_trunc_sat_f64_u(cT)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ao)
	F = base.F64_convert_i32_u(y)
	if base.F64_gt(f, float64(0)) == 0 {
		G = F
		t = V
		goto f
	}
	j = x + ao
	e = 0
	d = float64(0)
A:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(cs) <= uint32(e) {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ct) <= uint32(e) {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aS = *(*int64)(unsafe.Add(a, uint32(x+cu+e<<3)))
	if aS == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = F
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	cv = base.B2i32(-1 < e)
	if -1 < e {
		k = e
		goto B
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto C
	}
	ap = 0
D:
	k = ap
B:
	if 2147483646 < uint32(k) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(cw) <= uint32(k) {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(cx) <= uint32(k) {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = *(*int64)(unsafe.Add(a, uint32(x+cy+k<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
i:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bv
F:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = d
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	Fn1696(m, b+928, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if -1 < e {
		A = e
		goto G
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto H
	}
	as = 0
I:
	A = as
G:
	if 2147483646 < uint32(A) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto n
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	Fn1834(m, y, A, b+208)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bI
c:
	at = e + 1
	if at < e {
		goto J
	}
	N = at
K:
	aA = base.F64_convert_i32_s(N)
	if base.F64_gt(f, aA) != 0 {
		e = N
		d = aA
		goto A
	}
	G = F
	t = 72
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 1040
	return
L:
	Fn1758(m, 42, 6960)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1758(m, 42, 7032)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.F64_gt(f, float64(0)) == 0 {
		G = E
		t = q
		goto f
	}
	n = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = n
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ad
	bO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ad
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	Fn791(m, b+1024, b+560, b+544)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_eq(cW, float64(0)) != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = n
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bR
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	if s == 0 {
		goto o
	}
	if s != 7 {
		goto O
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		goto o
	}
O:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = n
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	bS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	bU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bU
	Fn792(m, b+1024, b+528, b+512)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = n
	if base.I32_wrap_i64(s) != 6 {
		goto L
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	Fn1696(m, b+816, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	Fn793(m, b+1024, b+416, b+400, b+384)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
N:
	aB = base.F64_add(n, float64(1))
	if base.F64_lt(aB, f) != 0 {
		n = aB
		goto M
	}
	G = E
	t = q
	goto f
k:
	Fn1758(m, 42, 5200)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aF
	goto x
a:
	return
y:
	if 11 < uint32(af+-80) {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(ci+base.I32_trunc_sat_f64_u(au))))
	if ag != -1 {
		an = ag
		goto Q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
	ah = b + 608
	B = float64(0)
	cj = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	cR = *(*float64)(unsafe.Add(a, uint32(ah)))
	u = ai + base.I32_trunc_sat_f64_u(cR)
	ck = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(ai+(ck-v)+-4)))
	if w < cj {
		h = B
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if -1 < aj {
		L = aj
		goto p
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	o = base.I32_wrap_i64(aJ)
	if 83 <= o {
		goto R
	}
	p = 1
j:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 < J {
		goto S
	}
	if w < v {
		h = B
		goto d
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(w-v), base.F64_convert_i32_u(p)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto q
	}
	K = base.I32_trunc_sat_f64_s(C)
T:
	if K < 0 {
		h = B
		goto d
	}
	L = K
p:
	h = base.F64_convert_i32_u(L)
d:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto r
	}
	am = base.I32_trunc_sat_f64_s(h)
U:
	an = am
Q:
	f = base.F64_convert_i32_s(an)
	goto b
P:
	R = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	aK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	Fn789(m, b+1024, b+656, b+640)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	T = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = av
	if base.I32_wrap_i64(T) == 1 {
		l = av
		goto V
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	Fn477(m, b+1024, b+624)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	l = cS
V:
	O = float64(0)
	if base.F64_gt(l, O)|base.F64_lt(l, O) != 1 {
		f = O
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = l
		goto W
	}
	aw = float64(0)
	ax = base.F64_trunc(l)
	if base.F64_eq(ax, aw) != 0 {
		f = aw
		goto b
	}
	D = ax
W:
	ay = float64(0)
	if base.F64_le(D, ay) != 0 {
		f = ay
		goto b
	}
	az = float64(9.007199254740991e+15)
	if base.F64_gt(D, az) != 0 {
		f = az
		goto b
	}
	f = D
	goto b
R:
	if !(85 <= uint32(o)) {
		p = 2
		goto j
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto j
	}
	if o == 90 {
		goto X
	}
	ak = 8
Y:
	if o == 89 {
		goto Z
	}
	al = ak
aa:
	p = al
	goto j
X:
	ak = 4
	goto Y
Z:
	al = 2
	goto aa
q:
	cl = Fn1747(m, C)
	a = m.M
	K = cl
	goto T
S:
	if J*p+v <= w {
		L = J
		goto p
	}
	h = B
	goto d
r:
	cm = Fn1747(m, h)
	a = m.M
	am = cm
	goto U
z:
	Fn1758(m, 42, 6928)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aa
	goto i
g:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	aY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	Fn791(m, b+1024, b+192, b+176)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_eq(cU, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = F
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a1
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	if r == 0 {
		goto s
	}
	if r != 7 {
		goto ab
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(cV) == 0 {
		goto s
	}
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	Fn789(m, b+1024, b+160, b+144)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = d
	if base.I32_wrap_i64(r) != 6 {
		goto ac
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	Fn1696(m, b+864, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if -1 < e {
		z = e
		goto ad
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto ae
	}
	ar = 0
af:
	z = ar
ad:
	if 2147483646 < uint32(z) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto t
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
	Fn1834(m, y, z, b)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
	goto c
C:
	ap = -1
	goto D
m:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	aV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	Fn789(m, b+896, b+368, b+352)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto F
E:
	if i&4398046511104 != 0 {
		aq = b + 1024
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
ac:
	Fn1758(m, 42, 6960)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1758(m, 42, 7032)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ar = -1
	goto af
t:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	br = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	Fn794(m, b+848, b+48, b+32, b+16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
H:
	as = -1
	goto I
n:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	bL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	Fn794(m, b+912, b+256, b+240, b+224)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto c
J:
	N = 2147483647
	goto K
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, ai, aj, bf, bg, bh, j, ak, bi, bj, bk, al, bl, k, am, bm int64
	var bn, bo, bp, bq, an, br, bs, bt, bu, bv, bw, bx, by, l, ao, bz int64
	var bA, bB, bC, bD, ap, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aq int64
	var bO, bP, bQ, bR, bS, ar, bT, bU, bV, bW, bX, bY, as, bZ, b0, b1 int64
	var b2, b3, b4, b5, at, au, av, aw, b6, b7, b8, b9, ca, n, ax, cb int64
	var cc, cd, ce, cf, ay, cg, ch, ci, cj, ck, az, cl, cm, cn, co, cp int64
	var aA, cq, cr, cs, ct, cu, cv, cw, cx, aB, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, aC, aD, aE, aF, cH, cI int64
	var cJ, b, d, x, y, p, aG, aH, aI, g, aJ, O, cK, aK, e, c int32
	var aL, q, cL, cM, cN, aM, cO, aN, aO, P, z, cP, cQ, cR, cS, A int32
	var cT, aP, B, aQ, cU, aR, r, cV, cW, cX, aS, cY, aT, s, cZ, c0 int32
	var c1, aU, c2, aV, C, c3, aW, D, c4, aX, aY, c5, Q, R, aZ, S int32
	var a0, c6, c7, c8, E, a1, a2, c9, a3, F, da, G, H, a4, v, a5 int32
	var a6, w, T, db, U, V, dc, a7, I, W, X, t, J, Y, Z, aa int32
	var a8, a9, dd, de, ab, h, ba, u, df, dg, dh, bb, di, dj, dk, ac int32
	var bc, K, dl, bd, ad, dm, dn, do int32
	var dp, dq, f, dr, ds, ae, af, dt, be, du, L, dv, N, i, dw, ag float64
	var ah float64
	_ = cU
	o = 0
	cJ = m.G0
	b = cJ - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(l1)))
	x = base.I32_trunc_sat_f64_u(dp)
	y = *(*int32)(unsafe.Add(a, uint32(d+x)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = base.I32_wrap_i64(ai)
	if uint32(p+-11) < 2 {
		goto C
	}
	switch p + -67 {
	case 0:
		goto D
	case 1, 2, 3, 4:
		goto E
	case 5:
		goto d
	default:
	}
	if p == 195 {
		goto d
	}
E:
	if 4294967283 < uint32(p+-92) {
		goto d
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	Fn469(m, b+800, b+48)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn844(m, b+800, b+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn611(m, l0, b+16, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
e:
	m.G0 = b + 816
	return
D:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cG
	Fn469(m, b+800, b+544)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aC
	Fn844(m, b+800, b+528)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	Fn611(m, l0, b+512, b+496)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto e
d:
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = d + base.I32_trunc_sat_f64_u(du)
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 != -1 {
		I = a1
		goto F
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	a2 = b + 224
	L = float64(0)
	c9 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = *(*float64)(unsafe.Add(a, uint32(a2)))
	F = a3 + base.I32_trunc_sat_f64_u(dv)
	da = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(a3+(da-G)+-4)))
	if H < c9 {
		i = L
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < a4 {
		V = a4
		goto o
	}
	ca = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	v = base.I32_wrap_i64(ca)
	if 83 <= v {
		goto G
	}
	w = 1
f:
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < T {
		goto H
	}
	if H < G {
		i = L
		goto b
	}
	N = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto p
	}
	U = base.I32_trunc_sat_f64_s(N)
I:
	if U < 0 {
		i = L
		goto b
	}
	V = U
o:
	i = base.F64_convert_i32_u(V)
b:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto q
	}
	a7 = base.I32_trunc_sat_f64_s(i)
J:
	I = a7
F:
	W = 0
	X = I + y
	if W < X {
		goto K
	}
	t = W
L:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = J + x
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(t) {
		ab = J
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(t) {
		ab = J
		goto r
	}
	if uint32(Z) < uint32(aa) {
		goto M
	}
	a8 = aa
N:
	a9 = (a8 - t) << 3
	if a9 == 0 {
		goto O
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, J+dd+t<<3, int32(0), a9)
O:
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = de
r:
	*(*int32)(unsafe.Add(a, uint32(ab+x))) = t
	if I < 1 {
		goto P
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = W
Q:
	switch p + -67 {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if p == 195 {
		goto s
	}
R:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(h)
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	Fn789(m, b+800, b+144, b+128)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
t:
	ac = h + y
	ah = base.F64_convert_i32_s(ac)
	if -1 < ac {
		K = ac
		goto T
	}
	if base.F64_gt(ah, float64(0)) != 0 {
		goto U
	}
	bc = 0
V:
	K = bc
T:
	if 2147483646 < uint32(K) {
		goto u
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(K)) != 0 {
		goto u
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	Fn1834(m, base.I32_trunc_sat_f64_u(dw), K, b+64)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
W:
	bd = h + 1
	if bd < h {
		goto X
	}
	ad = bd
Y:
	if ad < I {
		h = ad
		goto Q
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(X)
	goto e
C:
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	dq = *(*float64)(unsafe.Add(a, uint32(l2)))
	aG = d + base.I32_trunc_sat_f64_u(dq)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(aI)
	g = d + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		a0 = y
		goto Z
	}
	O = d + aI
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = aJ
	e = y
	c = 0
	f = float64(0)
aa:
	bf = *(*int64)(unsafe.Add(a, uint32(d+cK+c<<3)))
	if bf == -1 {
		Q = aK
		R = e
		goto ab
	}
	if ai&4294967295 != 11 {
		goto ac
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	if -1 < c {
		q = c
		goto ad
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ae
	}
	aL = 0
af:
	q = aL
ad:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(f, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cL) <= uint32(q) {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cM) <= uint32(q) {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cN+q<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
h:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
ah:
	af = base.F64_convert_i32_s(e)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if -1 < e {
		D = e
		goto ai
	}
	if base.F64_gt(af, float64(0)) != 0 {
		goto aj
	}
	aW = 0
ak:
	D = aW
ai:
	if 2147483646 < uint32(D) {
		goto w
	}
	if base.F64_ne(af, base.F64_convert_i32_u(D)) != 0 {
		goto w
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	Fn1834(m, base.I32_trunc_sat_f64_u(dt), D, b+240)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
i:
	aX = e + 1
	if aX < e {
		goto al
	}
	aY = aX
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = c5
	R = aY
ab:
	aZ = c + 1
	if aZ < c {
		goto an
	}
	S = aZ
ao:
	be = base.F64_convert_i32_s(S)
	if base.F64_lt(be, base.F64_convert_i32_u(Q)) != 0 {
		aK = Q
		e = R
		c = S
		f = be
		goto aa
	}
	a0 = R
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(a0)
	goto e
g:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	goto h
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[22]))))
	P = aN * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[24])))
	if uint32(cP) <= uint32(z) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23]))) = z + aO
	cQ = *(*int32)(unsafe.Add(a, _consts[25]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(z)>>4)))) = uint8(cR)
	A = z
aq:
	cT = 0
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aP + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aQ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aP+aQ, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(A)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	cU = base.B2i32(-1 < c)
	if -1 < c {
		r = c
		goto ar
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto as
	}
	aR = 0
at:
	r = aR
ar:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(cV) <= uint32(r) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(cW) <= uint32(r) {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+cX+r<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
k:
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bs
av:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	dr = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1834(m, base.I32_trunc_sat_f64_u(dr), 0, b+448)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = by
	if -1 < c {
		s = c
		goto aw
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto ax
	}
	aT = 0
ay:
	s = aT
aw:
	if 2147483646 < uint32(s) {
		goto y
	}
	if base.F64_ne(f, base.F64_convert_i32_u(s)) != 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cZ) <= uint32(s) {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(c0) <= uint32(s) {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+c1+s<<3)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bF
aA:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	ds = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1834(m, base.I32_trunc_sat_f64_u(ds), 1, b+400)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bJ
	ae = base.F64_convert_i32_s(e)
	if -1 < e {
		C = e
		goto aB
	}
	if base.F64_gt(ae, float64(0)) != 0 {
		goto aC
	}
	aV = 0
aD:
	C = aV
aB:
	if 2147483646 < uint32(C) {
		goto z
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(C)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bL
	Fn1834(m, x, C, b+336)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	goto i
ae:
	aL = -1
	goto af
v:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = f
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	bk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	Fn789(m, b+752, b+320, b+304)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto ah
ag:
	if j&4398046511104 != 0 {
		aM = b + 704
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
a:
	return
ap:
	cS = Fn1760(m, aO, 72)
	a = m.M
	A = cS
	goto aq
as:
	aR = -1
	goto at
j:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	goto k
x:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = f
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn789(m, b+704, b+480, b+464)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	goto av
au:
	if k&4398046511104 != 0 {
		aS = b + 704
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
ax:
	aT = -1
	goto ay
l:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ap
	goto m
y:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = f
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	Fn789(m, b+704, b+432, b+416)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bD
	goto aA
az:
	if l&4398046511104 != 0 {
		aU = b + 704
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
aC:
	aV = -1
	goto aD
z:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ae
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bS
	Fn794(m, b+768, b+384, b+368, b+352)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto i
aj:
	aW = -1
	goto ak
w:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = af
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn794(m, b+736, b+288, b+272, b+256)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto i
al:
	aY = 2147483647
	goto am
an:
	S = 2147483647
	goto ao
G:
	if !(85 <= uint32(v)) {
		w = 2
		goto f
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto f
	}
	if v == 90 {
		goto aE
	}
	a5 = 8
aF:
	if v == 89 {
		goto aG
	}
	a6 = a5
aH:
	w = a6
	goto f
aE:
	a5 = 4
	goto aF
aG:
	a6 = 2
	goto aH
p:
	db = Fn1747(m, N)
	a = m.M
	U = db
	goto I
H:
	if T*w+G <= H {
		V = T
		goto o
	}
	i = L
	goto b
q:
	dc = Fn1747(m, i)
	a = m.M
	a7 = dc
	goto J
K:
	t = X
	goto L
M:
	a8 = Z
	goto N
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	goto t
c:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cr
	goto A
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	goto c
s:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_s(h)
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	Fn584(m, b+800, b+208, b+192)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cp
	goto t
S:
	ag = base.F64_convert_i32_s(h)
	if -1 < h {
		u = h
		goto aI
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto aJ
	}
	ba = 0
aK:
	u = ba
aI:
	if 2147483646 < uint32(u) {
		goto B
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(u)) != 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(df) <= uint32(u) {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dg) <= uint32(u) {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dh+u<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	goto c
aJ:
	ba = -1
	goto aK
B:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ag
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn789(m, b+800, b+176, b+160)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	goto A
aL:
	if n&4398046511104 != 0 {
		bb = b + 800
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
U:
	bc = -1
	goto V
u:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ah
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cy
	Fn794(m, b+800, b+112, b+96, b+80)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	goto W
X:
	ad = 2147483647
	goto Y
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, cs, b, aE, ct, cu, cv, aF, D, W, aG, n, E, X, aH, aI int32
	var aJ, aK, Y, aL, Z, u, aM, aN, aO, aP, F, aa, v, aQ, aR, aS int32
	var ab, ac, aT, aU, aV, aW, aX, cw, ad, G, aY, aZ, cx, a0, H, ae int32
	var cy, a1, af, a2, a3, w, a4, a5, i, c, e, o, I, cz, ag, x int32
	var a6, a7, a8, a9, J, ba, cA, cB, bb, bc, y, ah, cC, bd, cD, be int32
	var bf, cE, bg, K, cF, ai, aj, L, bh, bi, cG, N, ak, O, cH, bj int32
	var z, bk, bl, cI, bm, bn, cJ, bo, al, cK, cL, bp, am, bq, br, A int32
	var bs, cM, cN, an, ao, ap, cO, bt, cP, p, cQ, bu, bv, bw, cR, cS int32
	var cT, P, aq, cU, cV, bx, by, bz, bA, bB, bC, Q, cW, ar, as, cX int32
	var bD, bE, cY, R, bF, cZ, bG, bH, c0, bI, d, bJ, bK, S, bL, bM int32
	var T, bN, c1, at, c2, c3, c4, U, c5, c6, c7, c8, c9, da, db, dc int32
	var f, dd, B, q, bO, de, j, bP, au, bQ, bR, bS, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, g, k, r, do, dp, dq, bT, dr, bU, bV, bW int32
	var bX, ds, dt, bY, du, dv, dw, bZ, b0, b1, b2, b3, dx, dy, dz, b4 int32
	var b5, dA, b6, b7, dB, dC, dD, b8, dE, dF, av, dG, dH, dI, aw, dJ int32
	var dK, b9, dL, dM, dN, dO, dP, ca, cb, dQ, cc, cd, dR, dS, dT, ce int32
	var dU, dV, ax, dW, dX, dY, ay, dZ, d0, cf, d1, d2, d3, d4, d5 int32
	var cg, d6, d7, d8, d9, ea, eb, az, ec, aA, l, ch, ed, ee, ef, eg int64
	var ci, cj, eh, ei, ck, ej, ek, el, cl, em, en, cm, eo, ep, aB, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, cn int64
	var eC, h, aC, eD, C, s, eE, eF, co, cp, cq, cr, aD, eG, V float64
	_, _, _ = dc, dl, dp
	t = l5
	cs = m.G0
	b = cs - 320
	m.G0 = b
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = base.I32_wrap_i64(cg)
	if aE == 7 {
		aA = cg
		goto v
	}
	if aE != 36 {
		goto w
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	Fn651(m, b+256, b+240, b+224)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cu != 0 {
		goto k
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(eC) != 0 {
		goto k
	}
w:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eb
	Fn797(m, b+304, b+208)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = az
	ec = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ec
	if base.I32_wrap_i64(az) != 7 {
		goto b
	}
	aA = az
v:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = 0
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(l)
	if D == 5 {
		i = aF
		goto l
	}
	W = base.I32_trunc_sat_f64_u(h)
	aG = 2147483647
	if uint32(W) < uint32(aG) {
		goto x
	}
	n = aG
y:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(E+W)))
	if D != 67 {
		goto z
	}
	aH = 1
	aI = X << (uint(aH) % 32)
	if aH <= aI {
		goto A
	}
	w = 374761393
h:
	a4 = (int32(uint32(w)>>15) ^ w) * -2048144777
	a5 = (int32(uint32(a4)>>13) ^ a4) * -1028477379
	i = int32(uint32(a5)>>16) ^ a5
l:
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aC)
	if c == 0 {
		d = aF
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = e + c
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if I != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = cz * 20
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = ag + x
	if D != 5 {
		goto C
	}
	if ag < 1 {
		goto f
	}
	a7 = base.I32_trunc_sat_f64_u(h)
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto D
	}
	a9 = a8
E:
	J = x
F:
	ba = e + J
	cA = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if cA != a9 {
		goto G
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ba+18))))
	if cB&255 == 5 {
		p = J
		goto e
	}
G:
	bb = J + 20
	if bb < a6 {
		J = bb
		goto F
	}
f:
	d = 0
a:
	eE = *(*float64)(unsafe.Add(a, uint32(l4)))
	bJ = base.I32_trunc_sat_f64_u(eE)
	bK = 2147483647
	if uint32(bJ) < uint32(bK) {
		goto H
	}
	S = bK
I:
	eF = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = base.I32_trunc_sat_f64_u(eF)
	bM = 2147483647
	if uint32(bL) < uint32(bM) {
		goto J
	}
	T = bM
K:
	if d != 0 {
		goto L
	}
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = el
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	bN = base.I32_wrap_i64(cl)
	if bN == 7 {
		goto m
	}
	if bN != 33 {
		goto M
	}
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	Fn501(m, b+304, b+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(cm+-1) {
		goto N
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+304))
	cp = float64(0)
	V = base.F64_convert_i32_u(base.F64_gt(co, cp) | base.F64_lt(co, cp) ^ 1)
i:
	if base.F64_ne(V, float64(0)) != 0 {
		goto O
	}
P:
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	da = Fn502(m, b+16, b, i, t)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto c
	}
	g = c9
	k = da
n:
	r = g + c
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if do&16 == 0 {
		goto Q
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dq + 1
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if dr != 0 {
		goto R
	}
	bU = g + k*20 + bT
	*(*int32)(unsafe.Add(a, uint32(bU+12))) = S
	*(*int32)(unsafe.Add(a, uint32(bU+8))) = T
S:
	du = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = g + du
	b0 = 20
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+b0*k)))
	b2 = 3
	b3 = int32(uint32(b1)>>(uint(b2)%32)) & 252
	dx = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[88]))) = int32(int64(int32(1)<<(uint(b1)%32)) | int64(dx))
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dy) < uint32(b2) {
		goto d
	}
	if c == 0 {
		goto d
	}
	dz = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if b4 == dz {
		goto d
	}
	b5 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b4) {
		goto U
	}
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	b6 = int32(uint32(c) >> 5)
	b7 = dA + b6&134217472 + b6&224
	ey = *(*int64)(unsafe.Add(a, uint32(b7)))
	ez = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if ey&(int64(1)<<(uint(base.I64_extend_i32_u(b5))%64))&(ez^-1) == 0 {
		goto V
	}
U:
	dB = *(*int32)(unsafe.Add(a, _consts[20]))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(c)>>9)))) = uint8(dC)
V:
	dD = *(*int32)(unsafe.Add(a, _consts[25]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dD+b5))))
	if b8 == 7 {
		goto d
	}
	if b8 == 246 {
		goto d
	}
	dE = 7
	dF = *(*int32)(unsafe.Add(a, _consts[89]))
	av = int32(uint32(c) >> 13)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+av))))
	switch dG + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
d:
	dO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(dO) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	dP = 0
	ca = *(*int32)(unsafe.Add(a, _consts[18]))
	if ca == dP {
		goto b
	}
	cb = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ca) {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[19]))
	cc = int32(uint32(c) >> 5)
	cd = dQ + cc&134217472 + cc&224
	eA = *(*int64)(unsafe.Add(a, uint32(cd)))
	eB = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	if eA&(int64(1)<<(uint(base.I64_extend_i32_u(cb))%64))&(eB^-1) == 0 {
		goto Z
	}
Y:
	dR = *(*int32)(unsafe.Add(a, _consts[20]))
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(c)>>9)))) = uint8(dS)
Z:
	dT = *(*int32)(unsafe.Add(a, _consts[25]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(dT+cb))))
	if ce == 7 {
		goto b
	}
	if ce == 246 {
		goto b
	}
	dU = 7
	dV = *(*int32)(unsafe.Add(a, _consts[89]))
	ax = int32(uint32(c) >> 13)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+ax))))
	switch dW + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
b:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	m.G0 = b + 320
	return
g:
	Fn1758(m, 42, 6840)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn1758(m, 42, 6872)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = X + n
	if X < 4 {
		H = n
		ae = 374761393
		goto ac
	}
	G = n
	aY = 374761393
ad:
	aZ = G + 4
	cx = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	a0 = base.I32_rotl(cx*-1028477379+aY, int32(17)) * 668265263
	if G+8 <= ad {
		G = aZ
		aY = a0
		goto ad
	}
	H = aZ
	ae = a0
ac:
	if ad == H {
		af = ae
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	a1 = -1
	af = base.I32_rotl(cy&int32(int64(a1<<(uint((ad-H)<<3)%32))^int64(a1))*-1028477379+ae, int32(17)) * 668265263
ae:
	a2 = (int32(uint32(af)>>15) ^ af) * -2048144777
	a3 = (int32(uint32(a2)>>13) ^ a2) * -1028477379
	i = int32(uint32(a3)>>16) ^ a3
	goto l
k:
	Fn1758(m, 42, 6840)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
x:
	n = W
	goto y
A:
	aJ = aI + n
	aK = 0
	Y = aK
	aL = aK
	Z = 374761393
	u = n + 2
af:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+2))))
	aN = int32(int64(aM&255<<(uint(Y)%32)) | int64(aL))
	aO = Y + 8
	if aO != 32 {
		F = aO
		aa = aN
		v = Z
		goto ag
	}
	aP = 0
	F = aP
	aa = aP
	v = base.I32_rotl(aN*-1028477379+Z, int32(17)) * 668265263
ag:
	aQ = int32(uint32(aM) >> 8)
	if aQ == 0 {
		ab = F
		ac = aa
		goto ah
	}
	aR = int32(int64(aQ<<(uint(F)%32)) | int64(aa))
	aS = F + 8
	if aS == 32 {
		goto ai
	}
	ab = aS
	ac = aR
ah:
	if aJ <= u {
		goto aj
	}
	aV = ab
	aW = ac
	aX = v
ak:
	Y = aV
	aL = aW
	Z = aX
	u = u + 2
	goto af
aj:
	if ab == 0 {
		w = v
		goto h
	}
	w = base.I32_rotl(ac*-1028477379+v, int32(17)) * 668265263
	goto h
ai:
	aT = base.I32_rotl(aR*-1028477379+v, int32(17)) * 668265263
	aU = 0
	if u < aJ {
		aV = aU
		aW = aU
		aX = aT
		goto ak
	}
	w = aT
	goto h
B:
	if D != 5 {
		goto al
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bw != 0 {
		goto am
	}
	d = 0
	goto a
e:
	if p != 0 {
		goto an
	}
	d = 0
	goto a
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bc&8 != 0 {
		goto ao
	}
	if ag < 1 {
		goto f
	}
	y = x
ap:
	ah = e + y
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cC != i {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if bd == base.I32_trunc_sat_f64_u(h) {
		p = y
		goto e
	}
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ah+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ed = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	cD = Fn1850(m, b+112, b+96)
	a = m.M
	if cD != 0 {
		p = y
		goto e
	}
aq:
	be = y + 20
	if be < a6 {
		y = be
		goto ap
	}
	goto f
D:
	a9 = a7
	goto E
ao:
	if bc&32 == 0 {
		goto ar
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eg
	bf = b + 304
	cE = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	eD = *(*float64)(unsafe.Add(a, uint32(b+160)))
	K = bg + base.I32_trunc_sat_f64_u(eD)
	cF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ai = bg + cF
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	L = aj & 31
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = int32(1) << (uint(aj) % 32)
	if bi < 16 {
		N = cE
		goto o
	}
	if 15 < uint32(L) {
		goto as
	}
	C = base.F64_convert_i32_u(int32(5) << (uint(L) % 32))
at:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto p
	}
	N = base.I32_trunc_sat_f64_s(C)
o:
	ak = int32(int64(ai) + int64(int32(20)<<(uint(aj)%32)))
	if N == 0 {
		goto au
	}
	base.MemoryFill(m, ak, int32(0), N)
au:
	if bh < 1 {
		goto av
	}
	O = 0
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(ai+O*20)))
	bj = cH
ax:
	z = bj & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if bi < 32769 {
		goto ay
	}
	bk = 2
	bl = ak + int32(uint32(z)>>(uint(bk)%32))*20 + z<<(uint(bk)%32)&12
	cI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cI != 0 {
		goto q
	}
	bm = O + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	al = bm
az:
	if al != bh {
		O = al
		goto aw
	}
av:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = ci
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = ci
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	cL = cK & 223
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(cL)
ar:
	bp = e + x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+19)))
	bq = int32(int64(bp) + int64(int32(20)<<(uint(am)%32)))
	br = i
aA:
	A = br & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if int32(1)<<(uint(am)%32) < 32769 {
		goto aB
	}
	bs = 2
	cM = *(*int32)(unsafe.Add(a, uint32(bq+int32(uint32(A)>>(uint(bs)%32))*20+A<<(uint(bs)%32)&12)))
	an = cM
aC:
	if an == 0 {
		goto f
	}
	ao = x + -20 + an*20
	ap = e + ao
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cO != i {
		goto aD
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bt == base.I32_trunc_sat_f64_u(h) {
		p = ao
		goto e
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	eh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	cP = Fn1850(m, b+144, b+128)
	a = m.M
	if cP != 0 {
		p = ao
		goto e
	}
aD:
	br = A + 1
	goto aA
p:
	cG = Fn1747(m, C)
	a = m.M
	N = cG
	goto o
as:
	C = base.F64_convert_i32_s(int32(10) << (uint(L) % 32))
	goto at
aE:
	bo = O + 1
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(bo)
	al = bo
	goto az
q:
	bj = z + 1
	goto ax
ay:
	bn = ak + z>>3*20 + z<<1&14
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cJ == 0 {
		goto aE
	}
	goto q
aB:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(bq+A>>3*20+A<<1&14))))
	an = cN
	goto aC
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-cQ), float64(20)), float64(1))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(s, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(s)
		goto a
	}
aF:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aG
	}
	bu = 2147483647
aH:
	if base.F64_ne(s, s) != 0 {
		goto aI
	}
	bv = bu
aJ:
	d = bv
	goto a
aG:
	bu = -2147483648
	goto aH
aI:
	bv = 0
	goto aJ
aK:
	d = aq + 1
	goto a
al:
	if I != 1 {
		goto aL
	}
	d = 0
	goto a
am:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[90]))
	cT = *(*int32)(unsafe.Add(a, uint32(e+cS+I*24)+8))
	P = cT + e + 17
	aq = cR
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(P+-5)))
	if cU != base.I32_trunc_sat_f64_u(h) {
		goto aN
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cV&255 == 5 {
		goto aK
	}
aN:
	bx = aq + 1
	if bw != bx {
		P = P + 12
		aq = bx
		goto aM
	}
	d = 0
	goto a
aL:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[90]))
	bA = I * 24
	bB = bz + bA
	bC = e + bB
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(Q) {
		goto aO
	}
	if Q == 0 {
		d = by
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ar = e + cW + 8
	as = 0
aP:
	cX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cX == i {
		goto aQ
	}
	bD = as + 1
	if Q != bD {
		ar = ar + 12
		as = bD
		goto aP
	}
	d = 0
	goto a
r:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+bF+bA)+8))
	bG = e + cZ + R*12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != base.I32_trunc_sat_f64_u(h) {
		goto aR
	}
	d = R
	goto a
aQ:
	R = as + 1
	bF = bz
	goto r
aO:
	bE = Fn942(m, bB, Q, i)
	a = m.M
	if bE == 0 {
		d = by
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[90]))
	R = bE
	bF = cY
	goto r
aR:
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	ej = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	c0 = Fn1850(m, b+192, b+176)
	a = m.M
	if c0 != 0 {
		goto aS
	}
	bI = 0
aT:
	d = bI
	goto a
aS:
	bI = R
	goto aT
H:
	S = bJ
	goto I
J:
	T = bL
	goto K
L:
	dc = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*int32)(unsafe.Add(a, _consts[90]))
	B = f + c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if q != 0 {
		goto aU
	}
	bO = B + 12
aV:
	de = *(*int32)(unsafe.Add(a, uint32(bO)))
	j = d + -1
	if q != 0 {
		goto aW
	}
	bP = 20
aX:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+de+j*bP+16))))
	if au&2 != 0 {
		goto s
	}
	if au&5 != t&7 {
		goto g
	}
	if au&8 != 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if q != 0 {
		goto aY
	}
	bR = j*20 + 8
aZ:
	bS = bR + f
	df = *(*int32)(unsafe.Add(a, uint32(bS+bQ)+4))
	if df != S {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bS+bQ)))
	if dg != T {
		goto g
	}
	if t&8 != 0 {
		goto g
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aC
	if q == 0 {
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, _consts[90]))
	di = *(*int32)(unsafe.Add(a, uint32(f+dh+q*24)+8))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f+di+j*12+16))))
	if t == dj {
		g = f
		k = j
		goto n
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ex
	Fn503(m, b+304, b+80)
	a = m.M
a0:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dk&16 == 0 {
		goto a1
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dm + 1
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+dn+j*20)+16)) = uint8(t)
	g = f
	k = j
	goto n
m:
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+base.I32_trunc_sat_f64_u(eG))+4)))
	V = base.F64_convert_i32_u(c8 & 1)
	goto i
M:
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	Fn797(m, b+288, b+32)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c6 != 7 {
		goto P
	}
	goto m
N:
	if base.B2i32(cm == 0) != 0 {
		V = base.F64_convert_i32_u(int32(1))
		goto i
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ep
	at = b + 48
	aB = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if aB != 1 {
		goto a2
	}
	cq = *(*float64)(unsafe.Add(a, uint32(at)))
	cr = float64(0)
	U = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
j:
	V = base.F64_convert_i32_u(base.B2i32(U == 0))
	goto i
a2:
	aD = *(*float64)(unsafe.Add(a, uint32(at)))
	if aB&-129 == 67 {
		c2 = 0
		c3 = *(*int32)(unsafe.Add(a, _consts[1]))
		c4 = *(*int32)(unsafe.Add(a, uint32(c3+base.I32_trunc_sat_f64_u(aD))))
		U = base.B2i32(c4 != c2)
		goto j
	}
	if aB == 4 {
		U = base.F64_ne(aD, float64(0))
		goto j
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto j
aU:
	bO = f + dd + q*24 + 8
	goto aV
aW:
	bP = 12
	goto aX
aY:
	bR = j<<3 + j&-8 + 8
	goto aZ
a3:
	dv = *(*int32)(unsafe.Add(a, _consts[90]))
	dw = *(*int32)(unsafe.Add(a, uint32(g+dv+bY*24)+8))
	bZ = g + dw + 8
	b0 = bV
	goto T
R:
	bV = 12
	bW = k << 3
	bX = g + bW + k&-8 + bT
	*(*int32)(unsafe.Add(a, uint32(bX+bV))) = S
	*(*int32)(unsafe.Add(a, uint32(bX+8))) = T
	ds = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dt = 255
	*(*uint8)(unsafe.Add(a, uint32(g+ds+k+bW&-64))) = uint8(dt)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if bY != 0 {
		goto a3
	}
	goto S
t:
	dN = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(c)>>4)))) = uint8(dE)
	goto d
X:
	if c&8191 != 0 {
		goto d
	}
	goto t
W:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[91]))
	aw = dI + av*12
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dJ&8 == dH {
		b9 = av
		goto a4
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	b9 = dK
a4:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	dM = base.I32_rem_u_s(c-b9<<13, dL)
	if dM == 0 {
		goto t
	}
	goto d
u:
	d3 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(c)>>4)))) = uint8(dU)
	goto b
ab:
	if c&8191 != 0 {
		goto b
	}
	goto u
aa:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[91]))
	ay = dY + ax*12
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if dZ&8 == dX {
		cf = ax
		goto a5
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cf = d0
a5:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	d2 = base.I32_rem_u_s(c-cf<<13, d1)
	if d2 == 0 {
		goto u
	}
	goto b
	goto b
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, T, aC, aD, bX, bY, bZ, t, b0, b1, b2, b3, f, b4, U, b5 int64
	var u, b6, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf, aF, cg, ch, aG int64
	var ci, cj, aH, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, V, cv int64
	var E, W, g, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, j int64
	var cN, b, cO, aI, cP, k, X, aJ, l, F, Y, aK, aL, aM, aN, Z int32
	var aO, aa, v, aP, aQ, aR, aS, G, ab, w, aT, aU, aV, ac, ad, aW int32
	var aX, aY, aZ, a0, ae, H, a1, a2, cQ, a3, I, af, cR, a4, ag, a5 int32
	var a6, x, a7, a8, h, n, a9, ba, c, cS, bb, y, cT, cU, cV, bc int32
	var d, z, ah, ai, o, bd, J, be, cW, cX, bf, bg, A, aj, cY, bh int32
	var cZ, bi, ak, al, K, bj, bk, bl, L, am, N, c0, bm, B, bn, bo int32
	var c1, bp, bq, c2, br, an, c3, c4, bs, ao, bt, bu, C, bv, c5, c6 int32
	var ap, aq, ar, c7, bw, c8, p, c9, bx, da, db, dc, O, as, dd, de int32
	var by, bz, bA, bB, bC, P, df, at, au, dg, bD, bE, dh, Q, bF, di int32
	var bG, bH, dj, bI, bJ, av, aw, dk, D, bK, bL, bM, bN, dl, dm, dn int32
	var do, dp, dq, bO, bP, bQ, dr, ds, dt, du, bR, dv, dw, bS, bT, q int32
	var bU, ax, dx, dy, dz, bV, dA, dB, dC, dD int32
	var ay, dE, R, e, dF, az, dG, i, r, dH, dI, bW, dJ, S, aA, dK float64
	var dL, s float64
	_, _ = cS, cT
	aB = 0
	cN = m.G0
	b = cN - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		R = ay
		t = T
		goto j
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		R = ay
		t = T
		goto j
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn795(m, b+448, b+384, b+368)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	R = dE
	t = bZ
j:
	aI = base.I32_wrap_i64(t)
	if aI != 5 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = R
k:
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b4
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_wrap_i64(f)
	if k == 5 {
		h = 0
		goto l
	}
	X = base.I32_trunc_sat_f64_u(e)
	aJ = 2147483647
	if uint32(X) < uint32(aJ) {
		goto y
	}
	l = aJ
z:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(F+X)))
	if k != 67 {
		goto A
	}
	aK = 1
	aL = Y << (uint(aK) % 32)
	if aK <= aL {
		goto B
	}
	x = 374761393
g:
	a7 = (int32(uint32(x)>>15) ^ x) * -2048144777
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477379
	h = int32(uint32(a8)>>16) ^ a8
l:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	if U == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_u(e)
	a9 = 2147483647
	if uint32(n) < uint32(a9) {
		goto C
	}
	ba = a9
D:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	cS = base.B2i32(k != 5)
	az = dF
	u = U
E:
	bb = base.I32_trunc_sat_f64_u(az)
	if u != 7 {
		goto F
	}
	if bb == 0 {
		goto c
	}
F:
	y = base.I32_wrap_i64(u)
	cT = base.B2i32(y != 33)
	if y != 33 {
		goto G
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn796(m, l0, b+160, b+144, b+128)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
h:
	m.G0 = b + 480
	return
b:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = R
	if aI&-129 == 67 {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn694(m, b+448, b+352)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto k
y:
	l = X
	goto z
A:
	ae = Y + l
	if Y < 4 {
		I = l
		af = 374761393
		goto H
	}
	H = l
	a1 = 374761393
I:
	a2 = H + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(F+4+H)))
	a3 = base.I32_rotl(cQ*-1028477379+a1, int32(17)) * 668265263
	if H+8 <= ae {
		H = a2
		a1 = a3
		goto I
	}
	I = a2
	af = a3
H:
	if ae == I {
		ag = af
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F+I)+4))
	a4 = -1
	ag = base.I32_rotl(cR&int32(int64(a4<<(uint((ae-I)<<3)%32))^int64(a4))*-1028477379+af, int32(17)) * 668265263
J:
	a5 = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	a6 = (int32(uint32(a5)>>13) ^ a5) * -1028477379
	h = int32(uint32(a6)>>16) ^ a6
	goto l
B:
	aM = aL + l
	aN = 0
	Z = aN
	aO = aN
	aa = 374761393
	v = l + 2
K:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(F+v+2))))
	aQ = int32(int64(aP&255<<(uint(Z)%32)) | int64(aO))
	aR = Z + 8
	if aR != 32 {
		G = aR
		ab = aQ
		w = aa
		goto L
	}
	aS = 0
	G = aS
	ab = aS
	w = base.I32_rotl(aQ*-1028477379+aa, int32(17)) * 668265263
L:
	aT = int32(uint32(aP) >> 8)
	if aT == 0 {
		ac = G
		ad = ab
		goto M
	}
	aU = int32(int64(aT<<(uint(G)%32)) | int64(ab))
	aV = G + 8
	if aV == 32 {
		goto N
	}
	ac = aV
	ad = aU
M:
	if aM <= v {
		goto O
	}
	aY = ac
	aZ = ad
	a0 = w
P:
	Z = aY
	aO = aZ
	aa = a0
	v = v + 2
	goto K
O:
	if ac == 0 {
		x = w
		goto g
	}
	x = base.I32_rotl(ad*-1028477379+w, int32(17)) * 668265263
	goto g
N:
	aW = base.I32_rotl(aU*-1028477379+w, int32(17)) * 668265263
	aX = 0
	if v < aM {
		aY = aX
		aZ = aX
		a0 = aW
		goto P
	}
	x = aW
	goto g
c:
	if k != 1 {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bS + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if bS == 195 {
		goto m
	}
R:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn789(m, b+464, b+16, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
f:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = dL
	j = cM
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto h
C:
	ba = n
	goto D
G:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	Fn797(m, b+464, b+336)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bc = base.I32_trunc_sat_f64_u(dG)
	if bc == 0 {
		goto a
	}
	d = c + bc
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if z != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah * 20
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = ai + o
	if k != 5 {
		goto U
	}
	if ai < 1 {
		goto a
	}
	J = o
V:
	be = c + J
	cW = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if cW != ba {
		goto W
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(be+18))))
	if cX&255 == 5 {
		p = J
		goto e
	}
W:
	bf = J + 20
	if bf < bd {
		J = bf
		goto V
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	co = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	if y == 7 {
		goto n
	}
	if y != 33 {
		goto X
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	Fn799(m, b+448, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bW = dH
	V = cr
Y:
	if base.I32_wrap_i64(V) != 0 {
		S = bW
		E = V
		goto Z
	}
aa:
	Fn714(m, b+464, y)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	S = dJ
	E = cv
Z:
	if base.I32_trunc_sat_f64_u(S) == bb {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	if E != 0 {
		az = S
		u = E
		goto E
	}
	goto c
o:
	bL = bK & 65535
	if bL != 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = D * 20
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bM+bN+16))))
	if dl&1 == 0 {
		goto c
	}
	bO = bM
	bP = bN + 8
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	bQ = *(*int32)(unsafe.Add(a, uint32(c+bP+bO)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bQ)
	if bQ != 0 {
		goto ad
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto h
i:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	D = aw + -1
	bK = dk
	goto o
p:
	if av == 0 {
		goto a
	}
	aw = av
	goto i
q:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ae
	}
	bI = 2147483647
af:
	if base.F64_ne(r, r) != 0 {
		goto ag
	}
	bJ = bI
ah:
	av = bJ
	goto p
T:
	if k != 5 {
		goto ai
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bx == 0 {
		goto a
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[90]))
	dc = *(*int32)(unsafe.Add(a, uint32(c+db+z*24)+8))
	O = c + 17 + dc
	as = da
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if dd != n {
		goto ak
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if de&255 == 5 {
		D = as
		bK = z
		goto o
	}
ak:
	by = as + 1
	if bx != by {
		O = O + 12
		as = by
		goto aj
	}
	goto a
e:
	if p == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-c9), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto q
	}
	av = base.I32_trunc_sat_f64_s(r)
	goto p
U:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bg&8 != 0 {
		goto al
	}
	if ai < 1 {
		goto a
	}
	A = o
am:
	aj = c + A
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cY != h {
		goto an
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bh == n {
		p = A
		goto e
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(aj+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	ce = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cZ = Fn1850(m, b+256, b+240)
	a = m.M
	if cZ != 0 {
		p = A
		goto e
	}
an:
	bi = A + 20
	if bi < bd {
		A = bi
		goto am
	}
	goto a
al:
	if bg&32 == 0 {
		goto ao
	}
	ak = c + o
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	K = al & 31
	bj = int32(1) << (uint(al) % 32)
	if bj < 16 {
		L = 0
		goto r
	}
	if 15 < uint32(K) {
		goto ap
	}
	i = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aq:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto s
	}
	L = base.I32_trunc_sat_f64_s(i)
r:
	am = int32(int64(ak) + int64(int32(20)<<(uint(al)%32)))
	if L == 0 {
		goto ar
	}
	base.MemoryFill(m, am, int32(0), L)
ar:
	if ah < 1 {
		goto as
	}
	N = 0
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+N*20)))
	bm = c0
au:
	B = bm & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bj < 32769 {
		goto av
	}
	bn = 2
	bo = am + int32(uint32(B)>>(uint(bn)%32))*20 + B<<(uint(bn)%32)&12
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if c1 != 0 {
		goto t
	}
	bp = N + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	an = bp
aw:
	if an != ah {
		N = an
		goto at
	}
as:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c4 = c3 & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c4)
ao:
	bs = c + o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+19)))
	bt = int32(int64(bs) + int64(int32(20)<<(uint(ao)%32)))
	bu = h
ax:
	C = bu & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ao)%32) < 32769 {
		goto ay
	}
	bv = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(C)>>(uint(bv)%32))*20+C<<(uint(bv)%32)&12)))
	ap = c5
az:
	if ap == 0 {
		goto a
	}
	aq = o + -20 + ap*20
	ar = c + aq
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c7 != h {
		goto aA
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bw == n {
		p = aq
		goto e
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	cg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	c8 = Fn1850(m, b+288, b+272)
	a = m.M
	if c8 != 0 {
		p = aq
		goto e
	}
aA:
	bu = C + 1
	goto ax
s:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aB
	}
	bk = 2147483647
aC:
	if base.F64_ne(i, i) != 0 {
		goto aD
	}
	bl = bk
aE:
	L = bl
	goto r
ap:
	i = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aq
aB:
	bk = -2147483648
	goto aC
aD:
	bl = 0
	goto aE
aF:
	br = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(br)
	an = br
	goto aw
t:
	bm = B + 1
	goto au
av:
	bq = am + B>>3*20 + B<<1&14
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if c2 == 0 {
		goto aF
	}
	goto t
ay:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+C>>3*20+C<<1&14))))
	ap = c6
	goto az
ai:
	if z == 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[90]))
	bA = z * 24
	bB = bz + bA
	bC = c + bB
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(P) {
		goto aG
	}
	if P == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	at = c + df + 8
	au = 0
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if dg == h {
		goto aI
	}
	bD = au + 1
	if P != bD {
		at = at + 12
		au = bD
		goto aH
	}
	goto a
u:
	di = *(*int32)(unsafe.Add(a, uint32(c+bF+bA)+8))
	bG = c + di + Q*12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == n {
		aw = Q
		goto i
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(bG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	ci = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	dj = Fn1850(m, b+320, b+304)
	a = m.M
	if dj == 0 {
		goto a
	}
	aw = Q
	goto i
aI:
	Q = au + 1
	bF = bz
	goto u
aG:
	bE = Fn942(m, bB, P, h)
	a = m.M
	if bE == 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, _consts[90]))
	Q = bE
	bF = dh
	goto u
ae:
	bI = -2147483648
	goto af
ag:
	bJ = 0
	goto ah
ab:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[90]))
	do = *(*int32)(unsafe.Add(a, uint32(c+dn+bL*24)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+D*12+16))))
	if dp&1 == dm {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dq
	bP = D<<3 + D&-8 + 8
	goto ac
ad:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn1170(m, l0, b+224, b+208)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	goto h
n:
	dI = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bR = c + base.I32_trunc_sat_f64_u(dI)
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+5)))
	dv = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = base.F64_convert_i32_s(dv)
	V = cu
	goto Y
X:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	Fn797(m, b+464, b+176)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if du != 7 {
		goto aa
	}
	goto n
m:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	Fn584(m, b+464, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto f
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	Fn789(m, b+464, b+112, b+96)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	goto f
S:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	q = base.I32_trunc_sat_f64_u(e)
aJ:
	if 2147483646 < uint32(q) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto w
	}
	aA = float64(0)
	W = 0
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = bU + base.I32_trunc_sat_f64_u(dK)
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(dx) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(dy) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g = *(*int64)(unsafe.Add(a, uint32(bU+dz+q<<3)))
	if g == 0 {
		s = aA
		j = W
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto aK
	}
	s = base.F64_reinterpret_i64(g)
	j = 1
	goto d
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aL
	}
	bT = 0
aM:
	q = bT
	goto aJ
aL:
	bT = -1
	goto aM
w:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn789(m, b+464, b+48, b+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	goto f
aK:
	if g&4398046511104 != 0 {
		bV = b + 464
		*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	s = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	j = int64(uint64(g)>>43) & 255
	goto d
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aV, aW, C, j, aX, aY, aZ, a0, V, W, X, Y, t, k, Z int64
	var a1, a2, a3, aa, a4, a5, D, E, a6, a7, a8, ab, a9, ba, bb, F int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, l, ac, bo, bp int64
	var bq, ad, br, bs, bt, G, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, af, bV, bW, bX, bY, bZ, ag, b0, b1, b2 int64
	var b3, b, H, b4, b5, q, ah, b6, ai, aj, b7, b8, b9, h, ca, cb int32
	var cc, ak, cd, al, ce, I, am, J, an, ao, ap, cf, aq, ar, w, K int32
	var as, cg, L, ch, ci, cj, ck, cl, at, au, n, f, x, av, aw, N int32
	var o, ax, r, cm, cn, co, ay, cp, y, cq, cr, az, aA, aB, cs, ct int32
	var cu, aC, p, aD, aE, aF, u, g, cv, cw, cx, aG, s, cy, cz, cA int32
	var aH, cB, cC, cD, aI, z, cE, aJ, A, cF, aK, O, cG, cH, cI, aL int32
	var P, cJ, cK, cL int32
	var cM, Q, cN, R, cO, aM, i, S, cP, e, aN, B, T, cQ, aO, aP float64
	var aQ, cR, d, U, aR, cS, aS, aT, v, aU float64
	c = 0
	b3 = m.G0
	b = b3 - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == c {
		goto j
	}
	if C != 7 {
		goto w
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto j
	}
w:
	H = base.I32_wrap_i64(C)
	if uint32(H+-1) < 2 {
		goto k
	}
	if H == 195 {
		goto k
	}
	if H != 67 {
		goto x
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn896(m, b+640, b+544, b+528, b+512)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
y:
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn513(m, l0, b+496, b+480)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 72 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	b6 = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(Q))+12))
	n = b6
	f = ah
b:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	x = f + base.I32_trunc_sat_f64_u(cO)
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= av {
		goto A
	}
	aU = float64(0)
B:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aU
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn991(m, b+816, b+16, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.G0 = b + 832
	return
j:
	Fn1758(m, 42, 5200)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	goto y
a:
	return
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[92]))
	if aj == 0 {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[1]))
		n = b7
		f = b8
		goto b
	}
	b9 = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(ca)>>(uint(q)%32))&1 == b9 {
		n = ai
		f = h
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	if cb == 0 {
		n = ai
		f = h
		goto b
	}
	cc = 0
	ak = *(*int32)(unsafe.Add(a, _consts[94]))
	if ak != 0 {
		al = ak
		goto C
	}
	Fn992(m, b+816)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[94]))
	al = cd
C:
	ce = *(*int32)(unsafe.Add(a, _consts[95]))
	I = base.I32_trunc_sat_f64_u(Q)
	am = 2147483647
	if uint32(I) < uint32(am) {
		goto D
	}
	J = am
E:
	an = (int32(uint32(J)>>16) ^ J) * 2146121005
	ao = (ce + -1) & (int32(uint32(an)>>15) ^ q ^ an)
	ap = *(*int32)(unsafe.Add(a, uint32(h+al+ao<<2)))
	if ap == 0 {
		n = cc
		f = h
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[92]))
	aq = ap
	ar = ao
	w = cf
F:
	K = h + w + aq<<4
	t = *(*int64)(unsafe.Add(a, uint32(K+-8)))
	if 18444492273895866367 < uint64(t) {
		goto G
	}
	L = w
	R = base.F64_reinterpret_i64(t)
l:
	if base.I32_trunc_sat_f64_u(R) != I {
		goto m
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if q != ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	n = ci
	f = h
	goto b
D:
	J = I
	goto E
H:
	n = cj
	f = h
	goto b
G:
	if t&4398046511104 != 0 {
		as = b + 816
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		cg = *(*int32)(unsafe.Add(a, _consts[92]))
		cN = *(*float64)(unsafe.Add(a, uint32(b)+816))
		L = cg
		R = cN
		goto l
	}
	L = w
	R = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
m:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[94]))
	cl = *(*int32)(unsafe.Add(a, _consts[95]))
	at = (cl + -1) & (ar + 1)
	au = *(*int32)(unsafe.Add(a, uint32(h+ck+at<<2)))
	if au != 0 {
		aq = au
		ar = at
		w = L
		goto F
	}
	goto H
I:
	Fn1758(m, 42, 42816)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = base.B2i32(q != 72) | base.B2i32(n != 0)
	N = base.I32_trunc_sat_f64_u(Q)
	aM = base.F64_convert_i32_u(N)
	o = -1
	i = float64(0)
J:
	if o != -1 {
		goto K
	}
	y = b + 768
n:
	D = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn512(m, b+816, b+432)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cP, float64(0)) != 0 {
		goto L
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn790(m, b+816, b+368)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aN = base.F64_add(i, e)
	if base.F64_gt(aN, float64(9.007199254740991e+15)) != 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	az = base.B2i32(a8&4294967295 != 72)
	if (base.F64_gt(aN, float64(4.294967295e+09))^-1|az|aw)&1 == 0 {
		goto N
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[96]))
	if ((base.F64_le(e, float64(2.147483647e+09))^-1)&base.B2i32(aB != aA)|az|aw)&1 == aA {
		goto O
	}
	if base.F64_gt(e, float64(0)) == 0 {
		v = i
		goto d
	}
	B = float64(0)
	T = i
P:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = B
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn791(m, b+816, b+128, b+112)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cQ, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = B
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn792(m, b+656, b+96, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn793(m, b+816, b+64, b+48, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
Q:
	aO = float64(1)
	aP = base.F64_add(T, aO)
	aQ = base.F64_add(B, aO)
	if base.F64_lt(aQ, e) != 0 {
		B = aQ
		T = aP
		goto P
	}
	v = aP
d:
	aL = o + 1
	if aL < o {
		goto R
	}
	P = aL
S:
	if P < av {
		o = P
		i = v
		goto J
	}
	aU = v
	goto B
K:
	S = base.F64_convert_i32_s(o)
	if -1 < o {
		r = o
		goto T
	}
	if base.F64_gt(S, float64(0)) != 0 {
		goto U
	}
	ax = 0
V:
	r = ax
T:
	if 2147483646 < uint32(r) {
		goto o
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(cm) <= uint32(r) {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cn) <= uint32(r) {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+co+r<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	y = b + 720
	goto n
U:
	ax = -1
	goto V
e:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	goto f
o:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = S
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	Fn789(m, b+720, b+464, b+448)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	y = b + 720
	goto n
W:
	if k&4398046511104 != 0 {
		ay = b + 816
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
L:
	if base.F64_ge(i, float64(9.007199254740991e+15)) != 0 {
		goto I
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn793(m, b+816, b+416, b+400, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	v = base.F64_add(i, float64(1))
	goto d
M:
	Fn1758(m, 42, 42816)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1758(m, 45, 42864)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aC = base.I32_trunc_sat_f64_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aC)
	p = f + aC
	if aB != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(e, base.F64_convert_i32_s(aD)) == 0 {
		u = aD
		goto p
	}
X:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	u = base.I32_trunc_sat_f64_s(e)
p:
	if u < 1 {
		aT = i
		goto Y
	}
	g = 0
	d = i
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cv) <= uint32(g) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cw) <= uint32(g) {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f+cx+g<<3)))
	if bn == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	U = base.F64_convert_i32_s(g)
	if -1 < g {
		s = g
		goto aa
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto ab
	}
	aG = 0
ac:
	s = aG
aa:
	if 2147483646 < uint32(s) {
		goto r
	}
	if base.F64_ne(U, base.F64_convert_i32_u(s)) != 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cy) <= uint32(s) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cz) <= uint32(s) {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cA+s<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bK
ae:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	A = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(A) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto t
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	Fn1834(m, N, A, b+272)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
c:
	aS = base.F64_add(d, float64(1))
	aK = g + 1
	if aK < g {
		goto ag
	}
	O = aK
ah:
	if O < u {
		g = O
		d = aS
		goto Z
	}
	aT = aS
Y:
	v = base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(u)), aT)
	goto d
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ai
	}
	aE = 2147483647
aj:
	if base.F64_ne(e, e) != 0 {
		goto ak
	}
	aF = aE
al:
	u = aF
	goto p
ai:
	aE = -2147483648
	goto aj
ak:
	aF = 0
	goto al
h:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ae
	goto i
g:
	aR = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aR
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn791(m, b+816, b+256, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Fn789(m, b+816, b+224, b+208)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	z = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(z) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto v
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn1834(m, N, z, b+144)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	goto c
ab:
	aG = -1
	goto ac
r:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	Fn789(m, b+688, b+352, b+336)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ae
ad:
	if l&4398046511104 != 0 {
		aH = b + 816
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	aI = 0
ao:
	z = aI
	goto am
an:
	aI = -1
	goto ao
v:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn794(m, b+672, b+192, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto c
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ap
	}
	aJ = 0
aq:
	A = aJ
	goto af
ap:
	aJ = -1
	goto aq
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	Fn794(m, b+672, b+320, b+304, b+288)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
ag:
	O = 2147483647
	goto ah
R:
	P = 2147483647
	goto S
}
func Fn797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, cI, cJ, cK, cL, aN, X, cM, cN, aO, aP, Y, aQ, Z, aR int64
	var aS, E, aT, aU, aV, cO, t, cP, cQ, aW, aa, cR, cS, aX, aY, ab int64
	var aZ, ac, a0, a1, F, a2, a3, a4, cT, cU, cV, a5, ad, cW, cX, a6 int64
	var a7, ae, a8, af, a9, ba, G, bb, bc, bd, cY, be, bf, bg, bh, ag int64
	var bi, bj, bk, cZ, c0, c1, H, bl, c2, c3, c4, c5, c6, bm, i, bn int64
	var bo, bp, bq, br, bs, c7, c8, c9, bt, bu, da, db, dc, dd, k, bv int64
	var de, bw, bx, df, dg, dh, di, by, bz, bA, dj, dk, dl, bB, bC, bD int64
	var dm, dn, do, bE, bF, bG, dp, dq, dr, u, ds, dt, du, dv int64
	var dw, b, e, dx, dy, bH, dz, bI, dA, dB, dC, l, v, dD, dE, dF int32
	var ah, dG, I, ai, n, dH, dI, dJ, dK, dL, J, dM, dN, dO, dP, dQ int32
	var aj, dR, dS, c, bJ, ak, bK, dT, K, dU, bL, al, bM, am, bN, dV int32
	var dW, bO, bP, bQ, bR, L, an, bS, dX, N, dY, dZ, d0, d1, d2, bT int32
	var bU, ao, ap, aq, d3, o, w, d4, d5, d6, ar, d7, O, as, p, d8 int32
	var d9, ea, eb, ec, at, ed, ee, ef, eg, bV, P, au, q, eh, ei, ej int32
	var ek, el, r, x, em, en, eo, av, ep, Q, aw, s, eq, er, es, et int32
	var eu, ax, ev, ew, ex, ey, y, bW, z, ez, bX, eA, bY, bZ, j, b0 int32
	var R, eB, eC, eD, b1, eE, eF, b2, eG, eH, b3, eI, eJ, b4, b5, ay int32
	var S, eK, eL, b6, eM, b7, eN, b8, b9, ca, az, T, eO, eP, eQ, h int32
	var A, cb, cc, cd, eR, eS, ce, aA, cf, eT, eU, cg, eV, aB, ch, ci int32
	var B, cj, ck, cl, cm, eW, cn, eX, eY, eZ, e0, co, e1, e2, C, aC int32
	var e3, d, cp, e4, cq, aD, e5, e6, e7, e8, e9, fa, cr, cs, ct, aE int32
	var U, fb, fc, fd, V, aF, cu, cv, cw, fe, ff, cx, fg, cy, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, cz, cA, fr, aG, aH, cB, fs, ft int32
	var fu, aI, aJ, cC, cD, aK, cE, fv, cF, cG, cH, fw int32
	var fx, fy, fz, aL, f, W, fA, fB, fC, fD, fE, aM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dE, dM, dP, d0, d5, ed, eg, en, ev, ey, eB, eR, fm, fs
	g = 0
	dw = m.G0
	b = dw - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(D)
	if e != 7 {
		goto y
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
c:
	m.G0 = b + 656
	return
y:
	if e < 6 {
		goto z
	}
	if e != 72 {
		goto j
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(fx))+12))
	if bH == dx {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bH)
	goto c
z:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto c
j:
	dz = 0
	bI = *(*int32)(unsafe.Add(a, _consts[92]))
	if bI == dz {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	c = dA
	bJ = bI
B:
	ak = *(*int32)(unsafe.Add(a, _consts[94]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	if bK < 1 {
		K = ak
		goto k
	}
	if ak != 0 {
		K = ak
		goto k
	}
	Fn992(m, b+640)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[94]))
	K = dT
k:
	if K != 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = dU
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c+ao)+4))
	if bK < ap {
		goto m
	}
	aq = ap << 5
	if uint32(aq) < 8192 {
		goto D
	}
	d3 = m.G0
	o = d3 - 32
	m.G0 = o
	w = aq | 8
n:
	d4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d4 != 0 {
		goto E
	}
	Fn1762(m)
	a = m.M
	goto n
A:
	dB = 0
	dC = m.G0
	l = dC - 32
	m.G0 = l
	v = 16384
o:
	dD = *(*int32)(unsafe.Add(a, _consts[18]))
	if dD != 0 {
		goto F
	}
	Fn1762(m)
	a = m.M
	goto o
G:
	*(*int32)(unsafe.Add(a, _consts[92])) = J
	dQ = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+aj))) = dQ
	dR = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(aj+dR)+4)) = 1023
	dS = *(*int32)(unsafe.Add(a, _consts[92]))
	c = aj
	bJ = dS
	goto B
H:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dN
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	cO = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cO) >> 20)
	dO = *(*int32)(unsafe.Add(a, _consts[63]))
	dP = Fn1732(m, dO, 33561946, l)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23]))) = n + I
	dI = *(*int32)(unsafe.Add(a, _consts[25]))
	dJ = -2
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(n)>>4)))) = uint8(dJ)
	if I == 0 {
		J = n
		goto f
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dL+n, dK, I)
	J = n
	goto f
F:
	dE = 0
	cK = *(*int64)(unsafe.Add(a, _consts[64]))
	cL = *(*int64)(unsafe.Add(a, _consts[65]))
	aN = cK + cL
	X = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	cM = *(*int64)(unsafe.Add(a, _consts[67]))
	if cM < 51 {
		Z = X
		goto J
	}
	cN = *(*int64)(unsafe.Add(a, _consts[68]))
	aO = cN << 1
	aP = 134217728
	if aO < aP {
		goto K
	}
	Y = aP
L:
	if X < Y {
		goto M
	}
	aQ = X
N:
	Z = aQ
J:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(aS) < uint64(aR) {
		goto O
	}
	E = 0
P:
	aT = 1048576
	if uint64(aT) < uint64(E) {
		goto Q
	}
	aU = aT
R:
	if uint64(E) < uint64(Z) {
		goto S
	}
	aV = Z
T:
	if aN < aV {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, aN)
	a = m.M
U:
	if uint32(v) < 8193 {
		goto V
	}
	dF = Fn1782(m, v, dB)
	a = m.M
	J = dF
	goto f
K:
	Y = aO
	goto L
M:
	aQ = Y
	goto N
O:
	E = int64(uint64(aR-aS) >> 2)
	goto P
Q:
	aU = E
	goto R
S:
	aV = aU
	goto T
V:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[60]))))
	dG = Fn1780(m, ah)
	a = m.M
	if dG == 0 {
		goto H
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[22]))))
	ai = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	dH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	if uint32(dH) <= uint32(n) {
		v = I
		goto o
	}
	goto I
C:
	bL = *(*int32)(unsafe.Add(a, _consts[92]))
	fy = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = base.I32_trunc_sat_f64_u(fy)
	bM = 2147483647
	if uint32(al) < uint32(bM) {
		goto W
	}
	am = bM
X:
	bN = (int32(uint32(am)>>16) ^ am) * 2146121005
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[95]))
	bO = (int32(uint32(bN)>>15) ^ e ^ bN) & (dW + -1)
	bP = *(*int32)(unsafe.Add(a, uint32(c+K+bO<<2)))
	if bP == dV {
		ao = bL
		goto l
	}
	bQ = bO
	bR = bP
	L = bL
Y:
	an = c + L + bR<<4
	t = *(*int64)(unsafe.Add(a, uint32(an+-8)))
	if 18444492273895866367 < uint64(t) {
		goto Z
	}
	N = L
	aL = base.F64_reinterpret_i64(t)
p:
	if base.I32_trunc_sat_f64_u(aL) != al {
		goto q
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	if e != dY {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dZ)
	goto c
W:
	am = al
	goto X
aa:
	ao = N
	goto l
Z:
	if t&4398046511104 != 0 {
		bS = b + 640
		*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		dX = *(*int32)(unsafe.Add(a, _consts[92]))
		fz = *(*float64)(unsafe.Add(a, uint32(b)+640))
		N = dX
		aL = fz
		goto p
	}
	N = L
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
q:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[94]))
	d2 = *(*int32)(unsafe.Add(a, _consts[95]))
	bT = (d2 + -1) & (bQ + 1)
	bU = *(*int32)(unsafe.Add(a, uint32(c+d1+bT<<2)))
	if bU != 0 {
		bQ = bT
		bR = bU
		L = N
		goto Y
	}
	goto aa
m:
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	b8 = 7
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[22]))))
	az = b9 * 12
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23])))
	eO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[24])))
	if uint32(eO) <= uint32(T) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23]))) = T + ca
	eP = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(T)>>4)))) = uint8(b8)
	h = T
ac:
	A = c + h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 281474976972800
	cb = h + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto ad
	}
	cd = cc
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cd
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[92]))
	ce = c + eS
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = aA + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	W = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = W
	eT = *(*int32)(unsafe.Add(a, _consts[92]))
	be = D + -1
	if 3 < uint64(be) {
		goto g
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	bf = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bf) {
		goto ag
	}
	bg = bf
ah:
	ag = bg
r:
	B = c + eT + aA<<4 + 8
	*(*int64)(unsafe.Add(a, uint32(B))) = ag
	if -1 < h {
		cl = h
		goto ai
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	cj = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	ck = cj
am:
	cl = ck
ai:
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cl
	cm = int32(uint32(e)>>3) & 28
	eW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93]))) = int32(int64(eW) | int64(int32(1)<<(uint(e)%32)))
	if e != 6 {
		goto an
	}
	cn = c + base.I32_trunc_sat_f64_u(f)
	eX = *(*int32)(unsafe.Add(a, uint32(cn)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[98]))))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(eY)
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	Fn646(m, b+640, b+240, b+224, b+208, 2)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<(uint(co)%32))+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(e1)
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bl = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	Fn646(m, b+640, b+192, b+176, b+160, co)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
	C = b + 640
	aC = b + 144
	e3 = m.G0
	d = e3 - 48
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if cp == 6 {
		goto ao
	}
	if cp != 33 {
		goto ap
	}
	e4 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = *(*float64)(unsafe.Add(a, uint32(aC)))
	aD = cq + base.I32_trunc_sat_f64_u(fA)
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if e5 == e4 {
		goto aq
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if e6 != 0 {
		goto ar
	}
aq:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bm
d:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	Fn726(m, C, d)
	a = m.M
s:
	m.G0 = d + 48
	fC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(fC, float64(0)) != 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	cs = 7
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[22]))))
	aE = cr * 12
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	fb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	if uint32(fb) <= uint32(U) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23]))) = U + ct
	fc = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(fc+int32(uint32(U)>>4)))) = uint8(cs)
	V = U
at:
	aF = c + V
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 281474976776192
	cu = V + 16
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto au
	}
	cw = cv
av:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cw
	bq = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(V)
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	Fn646(m, b+640, b+128, b+112, b+96, 8)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bt = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	da = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	Fn646(m, b+640, b+80, b+64, b+48, 10)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
b:
	fm = base.B2i32(e == 36)
	if e == 36 {
		goto aw
	}
	if e&2147483519 != 67 {
		goto ax
	}
aw:
	fn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(fn)
	bE = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	dp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	Fn646(m, b+640, b+32, b+16, b, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if e == 36 {
		goto t
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	fq = fp | 1
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(fq)
ax:
	if e != 72 {
		goto t
	}
	cz = 2147483647
	if uint32(h) < uint32(cz) {
		goto ay
	}
	cA = cz
az:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))+12)) = cA
t:
	fr = 0
	aG = *(*int32)(unsafe.Add(a, _consts[94]))
	if aG == fr {
		goto aA
	}
	aH = *(*int32)(unsafe.Add(a, _consts[95]))
	if aA<<2+8 <= aH*3 {
		goto aB
	}
aA:
	Fn992(m, b+640)
	a = m.M
aC:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto c
e:
	bW = 2147483647
	if uint32(y) < uint32(bW) {
		goto aD
	}
	z = bW
aE:
	ez = 0
	bX = *(*int32)(unsafe.Add(a, _consts[92]))
	eA = *(*int32)(unsafe.Add(a, uint32(c+bX)))
	bY = eA << 4
	if bY < ez {
		b7 = bX
		goto aF
	}
	bZ = int32(uint32(bY) >> 2)
	if uint32(bZ|1) < 3 {
		ay = 0
		goto aG
	}
	j = 0
	b0 = bZ
aH:
	R = c + z + j
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[92]))
	eD = *(*int32)(unsafe.Add(a, uint32(c+(j+eC))))
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	b1 = 4
	eE = *(*int32)(unsafe.Add(a, _consts[92]))
	eF = *(*int32)(unsafe.Add(a, uint32(c+(j+eE)+b1)))
	*(*int32)(unsafe.Add(a, uint32(R+b1))) = eF
	b2 = 8
	eG = *(*int32)(unsafe.Add(a, _consts[92]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+(j+eG)+b2)))
	*(*int32)(unsafe.Add(a, uint32(R+b2))) = eH
	b3 = 12
	eI = *(*int32)(unsafe.Add(a, _consts[92]))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+(j+eI)+b3)))
	*(*int32)(unsafe.Add(a, uint32(R+b3))) = eJ
	b4 = j + 16
	b5 = b0 + -4
	if b5 != 0 {
		j = b4
		b0 = b5
		goto aH
	}
	ay = b4
aG:
	S = 0
aI:
	eK = *(*int32)(unsafe.Add(a, _consts[92]))
	eL = *(*int32)(unsafe.Add(a, uint32(c+ay+(S+eK))))
	*(*int32)(unsafe.Add(a, uint32(c+(ay+z)+S))) = eL
	b6 = S + 4
	if b6 != 8 {
		S = b6
		goto aI
	}
	eM = *(*int32)(unsafe.Add(a, _consts[92]))
	b7 = eM
aF:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(c+b7))) = eN
	*(*int32)(unsafe.Add(a, _consts[92])) = z
	*(*int32)(unsafe.Add(a, uint32(c+z)+4)) = ap << 1
	goto m
D:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>3))+uint32(_consts[100]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[22]))))
	au = bV * 12
	q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[24])))
	if uint32(eh) <= uint32(q) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23]))) = q + P
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[25]))
	ek = 254
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(q)>>4)))) = uint8(ek)
	if P == ei {
		y = q
		goto e
	}
	base.MemoryFill(m, c+q, int32(0), P)
	y = q
	goto e
aK:
	y = at
	goto e
aL:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ee
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	cT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cT) >> 20)
	ef = *(*int32)(unsafe.Add(a, _consts[63]))
	eg = Fn1732(m, ef, 33561946, o)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = o + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[23]))) = p + O
	d9 = *(*int32)(unsafe.Add(a, _consts[25]))
	ea = -2
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(p)>>4)))) = uint8(ea)
	if O == 0 {
		at = p
		goto h
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ec+p, eb, O)
	at = p
	goto h
E:
	d5 = 0
	cP = *(*int64)(unsafe.Add(a, _consts[64]))
	cQ = *(*int64)(unsafe.Add(a, _consts[65]))
	aW = cP + cQ
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	cR = *(*int64)(unsafe.Add(a, _consts[67]))
	if cR < 51 {
		ac = aa
		goto aN
	}
	cS = *(*int64)(unsafe.Add(a, _consts[68]))
	aX = cS << 1
	aY = 134217728
	if aX < aY {
		goto aO
	}
	ab = aY
aP:
	if aa < ab {
		goto aQ
	}
	aZ = aa
aR:
	ac = aZ
aN:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(a1) < uint64(a0) {
		goto aS
	}
	F = 0
aT:
	a2 = 1048576
	if uint64(a2) < uint64(F) {
		goto aU
	}
	a3 = a2
aV:
	if uint64(F) < uint64(ac) {
		goto aW
	}
	a4 = ac
aX:
	if aW < a4 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, aW)
	a = m.M
aY:
	if uint32(w) < 8193 {
		goto aZ
	}
	d6 = Fn1782(m, w, 0)
	a = m.M
	at = d6
	goto h
aO:
	ab = aX
	goto aP
aQ:
	aZ = ab
	goto aR
aS:
	F = int64(uint64(a0-a1) >> 2)
	goto aT
aU:
	a3 = F
	goto aV
aW:
	a4 = a3
	goto aX
aZ:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[60]))))
	d7 = Fn1780(m, ar)
	a = m.M
	if d7 == 0 {
		goto aL
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[22]))))
	as = ar * 12
	p = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[23])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[24])))
	if uint32(d8) <= uint32(p) {
		w = O
		goto n
	}
	goto aM
aJ:
	el = m.G0
	r = el - 32
	m.G0 = r
	x = P
u:
	em = *(*int32)(unsafe.Add(a, _consts[18]))
	if em != 0 {
		goto a0
	}
	Fn1762(m)
	a = m.M
	goto u
a1:
	y = ax
	goto e
a2:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ew
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	cY = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(cY) >> 20)
	ex = *(*int32)(unsafe.Add(a, _consts[63]))
	ey = Fn1732(m, ex, 33561946, r)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = r + 32
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23]))) = s + Q
	er = *(*int32)(unsafe.Add(a, _consts[25]))
	es = -2
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(s)>>4)))) = uint8(es)
	if Q == 0 {
		ax = s
		goto i
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eu+s, et, Q)
	ax = s
	goto i
a0:
	en = 0
	cU = *(*int64)(unsafe.Add(a, _consts[64]))
	cV = *(*int64)(unsafe.Add(a, _consts[65]))
	a5 = cU + cV
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	cW = *(*int64)(unsafe.Add(a, _consts[67]))
	if cW < 51 {
		af = ad
		goto a4
	}
	cX = *(*int64)(unsafe.Add(a, _consts[68]))
	a6 = cX << 1
	a7 = 134217728
	if a6 < a7 {
		goto a5
	}
	ae = a7
a6:
	if ad < ae {
		goto a7
	}
	a8 = ad
a8:
	af = a8
a4:
	a9 = 134217728
	ba = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	if uint64(ba) < uint64(a9) {
		goto a9
	}
	G = 0
ba:
	bb = 1048576
	if uint64(bb) < uint64(G) {
		goto bb
	}
	bc = bb
bc:
	if uint64(G) < uint64(af) {
		goto bd
	}
	bd = af
be:
	if a5 < bd {
		goto bf
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, a5)
	a = m.M
bf:
	if uint32(x) < 8193 {
		goto bg
	}
	eo = Fn1782(m, x, 0)
	a = m.M
	ax = eo
	goto i
a5:
	ae = a6
	goto a6
a7:
	a8 = ae
	goto a8
a9:
	G = int64(uint64(a9-ba) >> 2)
	goto ba
bb:
	bc = G
	goto bc
bd:
	bd = bc
	goto be
bg:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[60]))))
	ep = Fn1780(m, av)
	a = m.M
	if ep == 0 {
		goto a2
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[22]))))
	aw = av * 12
	s = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	if uint32(eq) <= uint32(s) {
		x = Q
		goto u
	}
	goto a3
aD:
	z = y
	goto aE
ab:
	eQ = Fn1760(m, ca, b8)
	a = m.M
	h = eQ
	goto ac
ad:
	cd = cb
	goto ae
g:
	ag = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
bh:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bi:
	ag = base.I64_extend_i32_u(ci) | -2212217395085312
	goto r
ag:
	bg = 9221120237041090560
	goto ah
v:
	eU = 0
	cg = Fn1738(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cg + eV
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(f, float64(0))
	if uint64(bh) < 4294967296 {
		goto bj
	}
	ch = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ch
	ci = cg
	goto bi
bj:
	ch = 1
	goto bk
aj:
	cj = -2147483648
	goto ak
al:
	ck = 0
	goto am
an:
	if 8 < uint32(e+-40) {
		goto bl
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	if 18444492273895866367 < uint64(k) {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	if base.I32_wrap_i64(bv) != 0 {
		goto bn
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(fD) == 0 {
		goto b
	}
bn:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	Fn646(m, b+640, b+288, b+272, b+256, 10)
	a = m.M
	fg = m.ExcPending
	if fg == 0 {
		goto b
	}
a:
	return
ao:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = *(*float64)(unsafe.Add(a, uint32(aC)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(fB))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(fa)>>4) & 1)
	goto s
ap:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto s
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i = *(*int64)(unsafe.Add(a, uint32(cq+e7)))
	if i == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn1739(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
as:
	fd = Fn1760(m, ct, cs)
	a = m.M
	V = fd
	goto at
au:
	cw = cu
	goto av
bl:
	if e != 9 {
		goto bo
	}
	cy = c + base.I32_trunc_sat_f64_u(f)
	fh = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(fh)
	by = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	dl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	Fn646(m, b+640, b+336, b+320, b+304, 8)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+20)) = uint8(fj)
	goto b
bm:
	if k&4398046511104 != 0 {
		cx = b + 640
		*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
bo:
	if e != 72 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(fk)
	bB = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	dm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	do = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	Fn646(m, b+640, b+384, b+368, b+352, 8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
ay:
	cA = h
	goto az
aB:
	u = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18444492273895866367 < uint64(u) {
		goto bp
	}
	aI = aG
	aJ = aH
	aM = base.F64_reinterpret_i64(u)
x:
	cC = base.I32_trunc_sat_f64_u(aM)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bq
	}
	aK = cD
br:
	cE = (int32(uint32(aK)>>16) ^ aK) * 2146121005
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	cF = int32(uint32(cE)>>15) ^ fv ^ cE
bs:
	cG = cF & (aJ + -1)
	cH = c + aI + cG<<2
	fw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fw != 0 {
		cF = cG + 1
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = cf
	goto aC
bp:
	if u&4398046511104 != 0 {
		cB = b + 640
		*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		fs = 0
		ft = *(*int32)(unsafe.Add(a, _consts[94]))
		fu = *(*int32)(unsafe.Add(a, _consts[95]))
		fE = *(*float64)(unsafe.Add(a, uint32(b)+640))
		aI = ft
		aJ = fu
		aM = fE
		goto x
	}
	aI = aG
	aJ = aH
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto x
bq:
	aK = cC
	goto br
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, af, ag, bX, bY, ah, bZ, b0, b1, b2, b3, b4, ai, i, aj, ak int64
	var al, b5, H, b6, b7, am, an, b8, b9, ca, u, cb, I, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, ao, ap, cl, cm, aq, ar, cn, co, cp, cq int64
	var as, at, cr, cs, au, av, ct, cu, aw, cv, ax, ay, cw, cx, az, cy int64
	var cz, cA, cB, cC, aA, aB, cD, cE, aC, aD, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, aE, cN, aF, aG, aH, cO, aI, aJ, aK, cP, aL, aM, cQ, cR int64
	var cS, b, aN, aO, J, v, cT, cU, cV, cW, d, cX, w, aP, aQ, cY int32
	var aR, cZ, aS, aT, c0, aU, c, g, c1, aV, c2, aW, aX, c3, c4, c5 int32
	var aY, c6, aZ, a0, c7, c8, c9, da, a1, db, a2, a3, dc, dd, n, K int32
	var de, e, a4, df, a5, L, dg, dh, di, dj, dk, dl, dm, dn, a6, do int32
	var a7, dp, a8, dq, a9, ba, dr, ds, dt, du, dv, x, bb, bc, N, y int32
	var dw, dx, dy, z, h, dz, bd, be, bf, bg, dA, dB, dC, dD, dE, dF int32
	var dG, dH, bh, bi, O, A, dI, dJ, dK, B, j, dL, bj, bk, bl, bm int32
	var dM, dN, dO, bn, P, bo, C, bp, dP, bq, br, Q, R, dQ, bs, S int32
	var bt, bu, bv, T, o, U, p, bw, bx, q, V, dR, by, dS, bz, W int32
	var X, D, bA, bB, bC, E, Y, F, dT, bD, r, bE, bF, dU, bG, bH int32
	var dV, bI, Z, dW, dX, bJ, aa, bK, bL, s, bM, dY, dZ, ab, ac, ad int32
	var d0, bN, d1, t, bO, d2, d3, d4, d5 int32
	var d6, bP, d7, bQ, d8, d9, ea, eb, ec, bR, ed, ee, ef, eg, l, ae float64
	var bS, bT, G, bU, bV, bW, k float64
	_ = du
	f = 0
	cS = m.G0
	b = cS - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[22]))))
	J = aN * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23])))
	cT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[24])))
	if uint32(cT) <= uint32(v) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))) = v + aO
	cU = *(*int32)(unsafe.Add(a, _consts[25]))
	cV = 37
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(v)>>4)))) = uint8(cV)
	d = v
p:
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cX+d))) = 0
	w = d + 32
	aP = 0
q:
	aQ = 0
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = cY + w
	*(*uint8)(unsafe.Add(a, uint32(aR+-16))) = uint8(aQ)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(aR+-24))) = af
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = cZ + w
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(aS+-8))) = af
	aT = aP + 2
	if 4 != aT {
		w = w + 32
		aP = aT
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c0+d)+4)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == 6 {
		goto r
	}
	if aU != 33 {
		goto s
	}
r:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = c + d
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = d6
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto e
	}
	c1 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	if aV == c1 {
		goto e
	}
	if uint32(d) < uint32(aV) {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[19]))
	aW = int32(uint32(d) >> 5)
	aX = c2 + aW&134217472 + aW&224
	bX = *(*int64)(unsafe.Add(a, uint32(aX)))
	bY = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bY^-1) == 0 {
		goto e
	}
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[20]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>9)))) = uint8(c4)
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ah)
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bP
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto f
	}
	c5 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[18]))
	if aY == c5 {
		goto f
	}
	if uint32(d) < uint32(aY) {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[19]))
	aZ = int32(uint32(d) >> 5)
	a0 = c6 + aZ&134217472 + aZ&224
	bZ = *(*int64)(unsafe.Add(a, uint32(a0)))
	b0 = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b0^-1) == 0 {
		goto f
	}
u:
	c7 = *(*int32)(unsafe.Add(a, _consts[20]))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(d)>>9)))) = uint8(c8)
f:
	c9 = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(c9)
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bQ
	da = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a1 == da {
		goto h
	}
	if uint32(d) < uint32(a1) {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = int32(uint32(d) >> 5)
	a3 = db + a2&134217472 + a2&224
	b1 = *(*int64)(unsafe.Add(a, uint32(a3)))
	b2 = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b2^-1) == 0 {
		goto h
	}
v:
	dc = *(*int32)(unsafe.Add(a, _consts[20]))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(d)>>9)))) = uint8(dd)
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	n = b + 752
	K = b + 480
	de = m.G0
	e = de - 48
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if a4 == 6 {
		goto w
	}
	if a4 != 33 {
		goto x
	}
	df = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	d8 = *(*float64)(unsafe.Add(a, uint32(K)))
	L = a5 + base.I32_trunc_sat_f64_u(d8)
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if dg == df {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if dh != 0 {
		goto z
	}
y:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
c:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	Fn726(m, n, e)
	a = m.M
i:
	m.G0 = e + 48
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[103]))
	ea = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a6 = Fn1738(m, dm, 6)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = a6 + do
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(a7))) = dn + base.F64_eq(ea, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a6)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	H = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(H)
	eb = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eb
	dp = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a8 == dp {
		goto j
	}
	if uint32(d) < uint32(a8) {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, _consts[19]))
	a9 = int32(uint32(d) >> 5)
	ba = dq + a9&134217472 + a9&224
	b6 = *(*int64)(unsafe.Add(a, uint32(ba)))
	b7 = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b7^-1) == 0 {
		goto j
	}
A:
	dr = *(*int32)(unsafe.Add(a, _consts[20]))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(d)>>9)))) = uint8(ds)
j:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	Fn807(m, b+688, b+464, b+448, -2059810993)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4674852961443119104
	du = base.B2i32(u&4294967167 == 67)
	if u&4294967167 == 67 {
		goto B
	}
	bR = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bR
	if u&4294967167 == 67 {
		goto D
	}
	I = 195
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	if I&4294967167 == 67 {
		goto F
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cd
	Fn694(m, b+752, b+432)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
F:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	Fn739(m, b+752, b+416, b+400)
	a = m.M
	ed = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+760))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	bb = 7
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[22]))))
	N = x * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23])))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	if uint32(dw) <= uint32(y) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[23]))) = y + bc
	dx = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(y)>>4)))) = uint8(bb)
	z = y
H:
	h = c + z
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841730
	dz = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dz)
	bd = z + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto I
	}
	bf = be
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bf
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ed
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(z)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	if bg != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = 4505180175335426
	ao = 4697255923175915520
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	Fn721(m, b+752, b+384, 1048784, b+368)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
L:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	ar = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn808(m, b+752, b+352, b+336, b+320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn809(m, b+656, b+304, b+288)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dD != 0 {
		goto M
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(ee) == 0 {
		goto k
	}
M:
	au = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn807(m, b+752, b+272, b+256, 344506837)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	if base.I32_wrap_i64(aw) != 1 {
		goto k
	}
	ax = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	cw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn807(m, b+752, b+240, b+224, 344506837)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	if base.I32_wrap_i64(az) != 1 {
		goto N
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = ef
O:
	ae = float64(0)
	if base.F64_gt(l, ae)|base.F64_lt(l, ae) != 1 {
		G = ae
		goto g
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto P
	}
	G = l
g:
	dH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bP))))
	bU = base.F64_sub(G, base.F64_convert_i32_u(dH))
	if base.F64_lt(bU, float64(0)) == 0 {
		bV = bU
		goto Q
	}
k:
	bV = float64(0)
Q:
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
	bh = 7
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[22]))))
	O = x * 12
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	dI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	if uint32(dI) <= uint32(A) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23]))) = A + bi
	dJ = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(A)>>4)))) = uint8(bh)
	B = A
S:
	j = c + B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 281474976841730
	dL = 513
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dL)
	bj = B + 16
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto T
	}
	bl = bk
U:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(B)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	if bm != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = 4505317614288898
	aA = 4697256060614868992
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	Fn721(m, b+752, b+192, 1048856, b+176)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
W:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	aD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	Fn808(m, b+752, b+160, b+144, b+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	Fn797(m, b+640, b+112)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	bn = 328
	P = *(*int32)(unsafe.Add(a, uint32(c)+328))
	bo = P + bn
	if P < 4 {
		Q = bn
		R = 374761393
		goto X
	}
	C = 332
	bp = 374761393
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bq = base.I32_rotl(dP*-1028477379+bp, int32(17)) * 668265263
	br = C + 4
	if br <= bo {
		C = br
		bp = bq
		goto Y
	}
	Q = C + 0
	R = bq
X:
	if Q == bo {
		S = R
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+Q)+4))
	bs = -1
	S = base.I32_rotl(dQ&int32(int64(bs<<(uint(P<<3)%32))^int64(bs))*-1028477379+R, int32(17)) * 668265263
Z:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bt = base.I32_trunc_sat_f64_u(bW)
	if bt == 0 {
		goto b
	}
	bu = (int32(uint32(S)>>15) ^ S) * -2048144777
	bv = (int32(uint32(bu)>>13) ^ bu) * -1028477379
	T = int32(uint32(bv)>>16) ^ bv
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	Fn503(m, b+752, b+96)
	a = m.M
	o = c + bt
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bw&8 != 0 {
		goto aa
	}
	bx = U * 20
	if bx < 1 {
		goto b
	}
	q = p
ab:
	V = c + q
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if dR != T {
		goto ac
	}
	by = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if by == 328 {
		t = q
		goto d
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(by)
	aG = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	dS = Fn1850(m, b+48, b+32)
	a = m.M
	if dS != 0 {
		t = q
		goto d
	}
ac:
	bz = q + 20
	if bz < bx+p {
		q = bz
		goto ab
	}
b:
	m.G0 = b + 768
	return
o:
	cW = Fn1760(m, aO, 37)
	a = m.M
	d = cW
	goto p
s:
	Fn1758(m, 42, 33408)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	dj = *(*int32)(unsafe.Add(a, _consts[1]))
	d9 = *(*float64)(unsafe.Add(a, uint32(K)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+base.I32_trunc_sat_f64_u(d9))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[101]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(dl)>>4) & 1)
	goto i
x:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
z:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(a5+di)))
	if i == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn1739(m, e+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
B:
	bR = ec
	goto C
D:
	I = u
	goto E
G:
	dy = Fn1760(m, bc, bb)
	a = m.M
	z = dy
	goto H
I:
	bf = bd
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bg)
	goto L
N:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn477(m, b+752, b+208)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = eg
	goto O
P:
	bS = float64(0)
	bT = base.F64_trunc(l)
	if base.F64_eq(bT, bS) != 0 {
		G = bS
		goto g
	}
	G = bT
	goto g
R:
	dK = Fn1760(m, bi, bh)
	a = m.M
	B = dK
	goto S
T:
	bl = bj
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bm)
	goto W
d:
	if t == 0 {
		goto b
	}
	bO = c + t
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	d3 = d2 | 2
	*(*uint8)(unsafe.Add(a, uint32(bO)+16)) = uint8(d3)
	aL = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	Fn803(m, b+752, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto b
aa:
	if bw&32 == 0 {
		goto ad
	}
	W = c + p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	D = X & 31
	bA = int32(1) << (uint(X) % 32)
	if bA < 16 {
		E = 0
		goto l
	}
	if 15 < uint32(D) {
		goto ae
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
af:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	E = base.I32_trunc_sat_f64_s(k)
l:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if E == 0 {
		goto ag
	}
	base.MemoryFill(m, Y, int32(0), E)
ag:
	if U < 1 {
		goto ah
	}
	F = 0
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(W+F*20)))
	bD = dT
aj:
	r = bD & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if bA < 32769 {
		goto ak
	}
	bE = 2
	bF = Y + int32(uint32(r)>>(uint(bE)%32))*20 + r<<(uint(bE)%32)&12
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dU != 0 {
		goto n
	}
	bG = F + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	Z = bG
al:
	if Z != U {
		F = Z
		goto ai
	}
ah:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dX = dW & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dX)
ad:
	bJ = c + p
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+19)))
	bK = int32(int64(bJ) + int64(int32(20)<<(uint(aa)%32)))
	bL = T
am:
	s = bL & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto an
	}
	bM = 2
	dY = *(*int32)(unsafe.Add(a, uint32(bK+int32(uint32(s)>>(uint(bM)%32))*20+s<<(uint(bM)%32)&12)))
	ab = dY
ao:
	if ab == 0 {
		goto b
	}
	ac = p + -20 + ab*20
	ad = c + ac
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if d0 != T {
		goto ap
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bN == 328 {
		t = ac
		goto d
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bN)
	aJ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	d1 = Fn1850(m, b+80, b+64)
	a = m.M
	if d1 != 0 {
		t = ac
		goto d
	}
ap:
	bL = s + 1
	goto am
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aq
	}
	bB = 2147483647
ar:
	if base.F64_ne(k, k) != 0 {
		goto as
	}
	bC = bB
at:
	E = bC
	goto l
ae:
	k = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto af
aq:
	bB = -2147483648
	goto ar
as:
	bC = 0
	goto at
au:
	bI = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(bI)
	Z = bI
	goto al
n:
	bD = r + 1
	goto aj
ak:
	bH = Y + r>>3*20 + r<<1&14
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if dV == 0 {
		goto au
	}
	goto n
an:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK+s>>3*20+s<<1&14))))
	ab = dZ
	goto ao
}
func Fn991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, w, V, c, x, W, l, X, aN, Y, Z, y, z, aO int32
	var aa, A, ab, ac, B, C, n, ad, aP, ae, e, D, aQ, af, aR, ag int32
	var ah, aS, ai, o, aT, E, F, p, aj, ak, aU, q, G, r, aV, al int32
	var f, am, an, aW, ao, ap, aX, aq, H, aY, aZ, ar, I, as, at, g int32
	var au, a0, a1, J, K, L, a2, av, a3, h, a4, s, i, t, N, O int32
	var P, aw, ax, a5, a6, Q, d, u, R, S, T, ay, az, a7, a8, U int32
	var a9, ba, bb int32
	var j, aA, bc, k, bd float64
	var be, bf, v, bg, aB, aC, aD, bh, bi, bj, aE, aF, aG, aH, bk, aI int64
	var aJ, bl, bm, bn, bo, aK int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 72 {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(4.294967295e+09)) != 0 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn993(m, b+208, b+96)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if v == 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = base.I32_trunc_sat_f64_u(aA)
	if v != 7 {
		goto m
	}
	if w == 0 {
		goto a
	}
m:
	V = 304
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+304))
	W = x + V
	if x < 4 {
		y = V
		z = 374761393
		goto n
	}
	l = 308
	X = 374761393
o:
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)))
	Y = base.I32_rotl(aN*-1028477379+X, int32(17)) * 668265263
	Z = l + 4
	if Z <= W {
		l = Z
		X = Y
		goto o
	}
	y = l + 0
	z = Y
n:
	if y == W {
		A = z
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aa = -1
	A = base.I32_rotl(aO&int32(int64(aa<<(uint(x<<3)%32))^int64(aa))*-1028477379+z, int32(17)) * 668265263
p:
	if w == 0 {
		goto a
	}
	ab = (int32(uint32(A)>>15) ^ A) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	B = int32(uint32(ac)>>16) ^ ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn503(m, b+208, b+80)
	a = m.M
	C = c + w
	n = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ad&8 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aP * 20
	if ae < 1 {
		goto a
	}
	e = n
r:
	D = c + e
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ != B {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if af == 304 {
		h = e
		goto b
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(D+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(af)
	aC = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	bh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aR = Fn1850(m, b+16, b)
	a = m.M
	if aR != 0 {
		h = e
		goto b
	}
s:
	ag = e + 20
	if ag < ae+n {
		e = ag
		goto r
	}
a:
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(bd)
	if base.F64_gt(j, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(j)
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	N = t + s
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) <= uint32(i) {
		Q = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(P) <= uint32(i) {
		Q = t
		goto e
	}
	if uint32(O) < uint32(P) {
		goto t
	}
	aw = P
u:
	ax = (aw - i) << 3
	if ax == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryFill(m, t+a5+i<<3, int32(0), ax)
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = a6
e:
	*(*int32)(unsafe.Add(a, uint32(Q+s))) = i
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 224
	return
w:
	Fn1758(m, 42, 5152)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1758(m, 45, 5128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn794(m, b+208, b+144, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto f
b:
	if h == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h)+16)))
	if a4&8 == 0 {
		goto w
	}
	goto a
q:
	if ad&32 == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	ah = b + 208
	aS = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = *(*float64)(unsafe.Add(a, uint32(b+64)))
	o = ai + base.I32_trunc_sat_f64_u(bc)
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = ai + aT
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+19)))
	p = F & 31
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(1) << (uint(F) % 32)
	if ak < 16 {
		q = aS
		goto g
	}
	if 15 < uint32(p) {
		goto y
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(p) % 32))
z:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto h
	}
	q = base.I32_trunc_sat_f64_s(k)
g:
	G = int32(int64(E) + int64(int32(20)<<(uint(F)%32)))
	if q == 0 {
		goto A
	}
	base.MemoryFill(m, G, int32(0), q)
A:
	if aj < 1 {
		goto B
	}
	r = 0
C:
	aV = *(*int32)(unsafe.Add(a, uint32(E+r*20)))
	al = aV
D:
	f = al & int32(int64(int32(2)<<(uint(p)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto E
	}
	am = 2
	an = G + int32(uint32(f)>>(uint(am)%32))*20 + f<<(uint(am)%32)&12
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if aW != 0 {
		goto i
	}
	ao = r + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = ao
F:
	if H != aj {
		r = H
		goto C
	}
B:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = aE
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aE
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aZ = aY & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(aZ)
x:
	ar = c + n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+19)))
	as = int32(int64(ar) + int64(int32(20)<<(uint(I)%32)))
	at = B
G:
	g = at & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if int32(1)<<(uint(I)%32) < 32769 {
		goto H
	}
	au = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(g)>>(uint(au)%32))*20+g<<(uint(au)%32)&12)))
	J = a0
I:
	if J == 0 {
		goto a
	}
	K = n + -20 + J*20
	L = c + K
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 != B {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if av == 304 {
		h = K
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(av)
	aG = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	bk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	a3 = Fn1850(m, b+48, b+32)
	a = m.M
	if a3 != 0 {
		h = K
		goto b
	}
J:
	at = g + 1
	goto G
h:
	aU = Fn1747(m, k)
	a = m.M
	q = aU
	goto g
y:
	k = base.F64_convert_i32_s(int32(10) << (uint(p) % 32))
	goto z
K:
	aq = r + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aq)
	H = aq
	goto F
i:
	al = f + 1
	goto D
E:
	ap = G + f>>3*20 + f<<1&14
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aX == 0 {
		goto K
	}
	goto i
H:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(as+g>>3*20+g<<1&14))))
	J = a1
	goto I
d:
	if base.F64_gt(j, float64(0)) != 0 {
		goto L
	}
	d = 0
M:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	R = u + s
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(d) {
		U = u
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(T) <= uint32(d) {
		U = u
		goto j
	}
	if uint32(S) < uint32(T) {
		goto N
	}
	ay = T
O:
	az = (ay - d) << 3
	if az == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	base.MemoryFill(m, u+a7+d<<3, int32(0), az)
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	U = a8
j:
	*(*int32)(unsafe.Add(a, uint32(U+s))) = d
	goto f
t:
	aw = O
	goto u
L:
	d = -1
	goto M
N:
	ay = S
	goto O
c:
	return
}
