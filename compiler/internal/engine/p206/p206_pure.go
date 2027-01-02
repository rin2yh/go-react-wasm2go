package p206

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p205"
	"unsafe"
)

func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, aD, aE, s, d, c, p, aF, t, aG, aH, aI, e, aJ, u int32
	var g, aK, v, aL, aM, aN, aO, w, h, aP, x, aQ, aR, aS, aT, y int32
	var i, aU, z, aV, aW, aX, aY, A, j, aZ, B, a0, a1, a2, a3, C int32
	var k, a4, D, a5, a6, a7, a8, E, l, a9, F, ba, bb, bc, bd, G int32
	var n, be, H, bf, bg, bh, bi, I, o, bj, J, bk, bl, bm, f, bn int32
	var K, bo, bp, L, bq int32
	var N, O, br, bs, bt, P, Q, bu, bv, bw, bx, R, by, bz, bA, S int64
	var T, bB, bC, bD, bE, bF, bG, U, bH, bI, bJ, V, W, bK, bL, bM int64
	var bN, bO, bP, X, bQ, bR, bS, Y, Z, bT, bU, bV, bW, bX, bY, aa int64
	var bZ, b0, b1, ab, ac, b2, b3, b4, b5, b6, b7, ad, b8, b9, ca, ae int64
	var af, cb, cc, cd, ce, cf, cg, ag, ch, ci, cj, ah, ai, ck, cl, cm int64
	var cn, co, cp, aj, cq, cr, cs, ak, al, ct, cu, cv, cw, cx, cy, am int64
	var cz, cA, cB, an, ao, cC, cD, cE, cF, ap, q, cG, aq, ar, r, cH int64
	var as, at int64
	var cI, au, cJ, av, cK, aw, cL, ax, cM, ay, cN, az, cO, aA, cP, aB float64
	var cQ, cR, cS, cT, cU float64
	aC = m.G0
	b = aC - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aD-(b+1152)) < 131073 {
		goto b
	}
	Fn8678(m, b+1152)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	s = 2
	d = Fn10114(m, l1, s)
	a = m.M
	Fn9120(m, b+1136, s)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	p = c + base.I32_trunc_sat_f64_u(cI)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4607182418800017408
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aF)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	if t != 0 {
		goto c
	}
	aG = Fn10115(m, 552912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aG)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	br = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bt
	Fn9394(m, b+1088, b+768, 2332896, b+752)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	Q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	Fn9304(m, b+1088, b+736, b+720, b+704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = Fn10113(m, e+4885, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	au = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = au
	u = 2
	Fn9120(m, b+1120, u)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	g = c + base.I32_trunc_sat_f64_u(cJ)
	aK = 1538
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aK)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if v != 0 {
		goto e
	}
	aL = Fn10115(m, 552936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aL)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	by = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
	Fn9394(m, b+1088, b+688, 2332968, b+672)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	T = 4682478074581745664
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	Fn9304(m, b+1088, b+656, b+640, b+624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn10113(m, e+4886, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	av = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = av
	w = 2
	Fn9120(m, b+1088, w)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bG
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	h = c + base.I32_trunc_sat_f64_u(cK)
	aP = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aP)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if x != 0 {
		goto g
	}
	aQ = Fn10115(m, 552968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aQ)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	Fn9394(m, b+1088, b+608, 2333040, b+592)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	W = 4682479723849187328
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn9304(m, b+1088, b+576, b+560, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, e+4887, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	aw = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	y = 2
	Fn9120(m, b+1088, y)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bP
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	i = c + base.I32_trunc_sat_f64_u(cL)
	aU = 1538
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aU)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if z != 0 {
		goto i
	}
	aV = Fn10115(m, 553000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aV)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	Fn9394(m, b+1088, b+528, 2333112, b+512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	Z = 4682481373116628992
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Z
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	Fn9304(m, b+1088, b+496, b+480, b+464)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn10113(m, e+4888, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	ax = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ax
	A = 2
	Fn9120(m, b+1088, A)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	j = c + base.I32_trunc_sat_f64_u(cM)
	aZ = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aZ)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if B != 0 {
		goto k
	}
	a0 = Fn10115(m, 553032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(a0)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn9394(m, b+1088, b+448, 2333184, b+432)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
l:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	ac = 4683220794686308352
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ac
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	Fn9304(m, b+1088, b+416, b+400, b+384)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn10113(m, e+4889, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	ay = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ay
	C = 2
	Fn9120(m, b+1088, C)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b7
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	k = c + base.I32_trunc_sat_f64_u(cN)
	a4 = 1538
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(a4)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if D != 0 {
		goto m
	}
	a5 = Fn10115(m, 553064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a5)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	Fn9394(m, b+1088, b+368, 2333256, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
n:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	af = 4683221894197936128
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = af
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	Fn9304(m, b+1088, b+336, b+320, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn10113(m, e+4890, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	az = base.F64_convert_i32_u(a8)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = az
	E = 2
	Fn9120(m, b+1088, E)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cg
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	l = c + base.I32_trunc_sat_f64_u(cO)
	a9 = 1538
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(a9)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if F != 0 {
		goto o
	}
	ba = Fn10115(m, 553096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(ba)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	Fn9394(m, b+1088, b+288, 2333328, b+272)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
p:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	ai = 4683225192732819456
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn9304(m, b+1088, b+256, b+240, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn10113(m, e+4891, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	aA = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aA
	G = 2
	Fn9120(m, b+1088, G)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cp
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	n = c + base.I32_trunc_sat_f64_u(cP)
	be = 1538
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(be)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if H != 0 {
		goto q
	}
	bf = Fn10115(m, 553128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bf)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	Fn9394(m, b+1088, b+208, 2333400, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
r:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	al = 4683227391756075008
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	Fn9304(m, b+1088, b+176, b+160, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn10113(m, e+4892, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	aB = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aB
	I = 2
	Fn9120(m, b+1088, I)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cy
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	o = c + base.I32_trunc_sat_f64_u(cQ)
	bj = 1538
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bj)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if J != 0 {
		goto s
	}
	bk = Fn10115(m, 553160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bk)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	Fn9394(m, b+1088, b+128, 2333472, b+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
t:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	ao = 4683229590779330560
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	Fn9304(m, b+1088, b+96, b+80, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = c + d
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	K = c + bn
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(K)+304)))
	cR = *(*float64)(unsafe.Add(a, uint32(K)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ap
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	Fn9881(m, b+1088, b+48, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cS
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	L = c + bp
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(L)+320)))
	cT = *(*float64)(unsafe.Add(a, uint32(L)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ar
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	Fn9881(m, b+1088, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cU
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 3200
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(t)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(x)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(B)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(D)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(F)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(H)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(J)
	goto t
}
func Fn1576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, C, a5, a6 int64
	var o, D, a7, a8, p, E, a9, ba, bb, bc, bd, be, V, bf, bg, W int64
	var bh, F, bi, bj, bk, bl, X, x, f, bm, G, Y, bn, bo, H, bp int64
	var bq, I, g, Z, aa, br, bs, i, bt, bu, bv, bw, ab, y, bx, by int64
	var bz, bA, bB, bC, ac, ad, bD, bE, bF, j, bG, bH, bI, bJ, h, ae int64
	var af, bK, bL, bM, bN, ag, bO, bP, ah, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, ai, b9, ca, cb int64
	var cc, cd, aj, ak, ce, cf, cg, ch, ci int64
	var cj, b, al, J, ck, am, cl, cm, cn, co, cp, z, cq, cr, q, cs int32
	var an, ct, K, cu, ao, cv, cw, cx, ap, aq, A, L, r, e, N, d int32
	var cy, cz, ar, cA, cB, as, cC, cD, O, cE, cF, cG, at, cH, s, cI int32
	var cJ, cK, cL, cM, au, av, cN, aw, ax, ay, cO, P, cP, cQ, cR, Q int32
	var t, cS, R, cT, cU, cV, az, cW, cX, S, k, aA, cY, cZ, u, c0 int32
	var aB, c1, aC, aD, c2, c3, aE, c4, aF, aG, v, c5, aH, c6, c7 int32
	var c8, aI, aJ, c9, aK, B, da, aL, db, T, U, dc, aM, aN, w, aO float64
	var aP, dd, l, de, aQ, aR, aS, aT, df, dg, dh float64
	_ = cr
	c = 0
	cj = m.G0
	b = cj - 704
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	al = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if al != 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= J {
		goto C
	}
	C = -2251799813685248
D:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	q = J
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a6
	if q < 2 {
		D = -2251799813685248
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l1+cs)+176))
	if 18444492273895866367 < uint64(o) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	K = q
o:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	if K < 3 {
		E = -2251799813685248
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	p = *(*int64)(unsafe.Add(a, uint32(l1+cu)+184))
	if 18444492273895866367 < uint64(p) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
q:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	Fn9900(m, b+640, b+352, b+336)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(V+-1) {
		goto G
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto r
	}
c:
	aF = 2
	Fn9120(m, b+624, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+624))
	v = aG + base.I32_trunc_sat_f64_u(dh)
	c5 = 1794
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(c5)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aj
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aF)
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	if aH != 0 {
		goto H
	}
	c6 = Fn10115(m, 485888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(c6)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	ce = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	Fn9394(m, b+480, b+16, 2297256, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
I:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
s:
	m.G0 = b + 704
	return
t:
	r = l1 + 64
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	N = e + A
	x = X
	B = aK
	d = aq
d:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cy == 1 {
		ad = x
		aP = B
		au = d
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if cz != 72 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if ar <= d {
		goto e
	}
	if uint32(ar) <= uint32(d) {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cA) <= uint32(d) {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f = *(*int64)(unsafe.Add(a, uint32(e+cB+d<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto K
	}
	H = 1
	T = base.F64_reinterpret_i64(f)
v:
	i = H
	s = d + 1
	w = T
f:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	if i == 0 {
		goto w
	}
	if i != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(w) == 0 {
		goto w
	}
L:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	Fn10157(m, b+480, b+224, 3152, 4341552)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+480))
	Fn10157(m, b+560, b+208, 468040, 4341624)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	Fn9870(m, b+432, b+192, b+176, b+160)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	Fn9115(m, b+544, b+144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cM != 1 {
		Q = 0
		j = ab
		l = aO
		t = s
		goto x
	}
	ad = ab
	aP = aO
	au = s
u:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = av
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cN == av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bD == 38 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
O:
	P = r
P:
	bE = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cQ != 1 {
		Q = cP
		j = ad
		l = aP
		t = au
		goto x
	}
	goto u
B:
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	if al != 1 {
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	X = a2
	aK = c8
	aq = cm
	A = cn
	L = co
	goto t
C:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = *(*int64)(unsafe.Add(a, uint32(l1+ck)+168))
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
		q = J
		goto m
	}
	if n&4398046511104 == 0 {
		C = n
		goto D
	}
	am = b + 480
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	q = cl
	goto m
Q:
	cp = m.G0
	z = cp - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(z))) = 33554836
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	cr = Fn9991(m, cq, 33554854, z)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	K = q
	goto o
E:
	if o&4398046511104 == 0 {
		D = o
		goto n
	}
	an = b + 480
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	K = ct
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto q
F:
	if p&4398046511104 == 0 {
		E = p
		goto p
	}
	ao = b + 480
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	goto q
a:
	return
r:
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	bh = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	if base.I32_wrap_i64(W) == 72 {
		goto R
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	Fn9115(m, b+608, b+304)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	Fn10116(m, b+288)
	a = m.M
R:
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = 0
	X = F
	aK = float64(0)
	aq = ap
	A = base.I32_trunc_sat_f64_u(c9)
	L = ap
	goto t
G:
	if V == 0 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bg
	cw = Fn10003(m, b+320)
	a = m.M
	if cw == 0 {
		goto c
	}
	goto r
y:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if b9 != 0 {
		goto S
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto T
	}
S:
	Fn10117(m)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	Fn9116(m, b+480, b+32)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
T:
	if aE == 0 {
		goto c
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto s
e:
	aE = base.B2i32(L == 2)
	goto y
g:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(r))) = bW
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	bX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = b2
	*(*float64)(unsafe.Add(a, uint32(l1)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = L
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = b6
	u = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if u == 0 {
		goto h
	}
	c0 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	if aB == c0 {
		goto h
	}
	if uint32(u) < uint32(aB) {
		goto U
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[16]))
	aC = int32(uint32(u) >> 5)
	aD = c1 + aC&134217472 + aC&224
	b7 = *(*int64)(unsafe.Add(a, uint32(aD)))
	b8 = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	if b7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(b8^-1) == 0 {
		goto h
	}
U:
	c2 = *(*int32)(unsafe.Add(a, _consts[17]))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c2+int32(uint32(u)>>9)))) = uint8(c3)
h:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	goto s
z:
	aE = 1
	goto y
V:
	S = 2
	Fn9120(m, b+496, S)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(b)+496))
	k = e + base.I32_trunc_sat_f64_u(df)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(S)
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if aA != 0 {
		goto W
	}
	cY = Fn10115(m, 485856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(cY)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	Fn9394(m, b+480, b+64, 2297184, b+48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
X:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	goto z
x:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	Fn9150(m, b+512, b+128, b+112, Q)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+544))
	R = e + base.I32_trunc_sat_f64_u(de)
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(cT) < 3 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cU) <= 2 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+cV)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
j:
	af = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(af+-1) {
		goto Z
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto A
	}
	goto g
w:
	Fn10017(m, 42, 96968)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	Fn9207(m, b+480, b+272)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+488))
	U = *(*float64)(unsafe.Add(a, uint32(b)+480))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+608))
	O = e + base.I32_trunc_sat_f64_u(dc)
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cE) < 3 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(cF) <= 2 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+cG)+16))
	if g == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(g) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
l:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(aa+-1) {
		goto ab
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		i = I
		s = d
		w = U
		goto f
	}
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(A)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	Fn9424(m, b+480, b+240, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	db = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = bo
	T = db
	goto v
K:
	if f&4398046511104 == 0 {
		goto ac
	}
	as = b + 480
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	da = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = bm
	aL = da
ad:
	if base.I32_wrap_i64(G) != 0 {
		H = G
		T = aL
		goto v
	}
	goto b
ac:
	G = int64(uint64(f)>>43) & 255
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto ad
k:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	goto l
aa:
	if g&4398046511104 != 0 {
		at = b + 448
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
ab:
	if aa == 0 {
		i = I
		s = d
		w = U
		goto f
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	cH = Fn10003(m, b+256)
	a = m.M
	if cH != 0 {
		goto e
	}
	i = I
	s = d
	w = U
	goto f
M:
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cO
	goto O
N:
	dd = *(*float64)(unsafe.Add(a, uint32(r)))
	aw = base.I32_trunc_sat_f64_u(dd)
	if aw != 0 {
		goto ae
	}
	ax = 2
af:
	*(*int32)(unsafe.Add(a, _consts[13])) = ax
	if aw != 0 {
		goto ag
	}
	ay = l1 + 48
ah:
	P = ay
	goto P
ae:
	ax = 1
	goto af
ag:
	ay = r
	goto ah
i:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ae
	goto j
Y:
	if h&4398046511104 != 0 {
		az = b + 400
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
A:
	if Q != 2 {
		goto ai
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bN
	goto z
Z:
	if af == 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	cW = Fn10003(m, b+96)
	a = m.M
	if cW == 0 {
		goto g
	}
	goto A
ai:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(ag+-1) {
		goto aj
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		x = j
		B = l
		d = t
		goto d
	}
ak:
	goto V
aj:
	if ag == 0 {
		x = j
		B = l
		d = t
		goto d
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	cX = Fn10003(m, b+80)
	a = m.M
	if cX == 0 {
		x = j
		B = l
		d = t
		goto d
	}
	goto ak
W:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aA)
	goto X
H:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aH)
	goto I
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, x, c, g, aA, h, p, aB, y, z, A, aC, B int32
	var q, aD, aE, aF, aG, aH, aI, aJ, C, i, aK, j, r, aL, D, E int32
	var F, aM, aN, aO, aP, aQ, aR, aS, aT, G, e, aU, k, s, aV, H int32
	var I, J, K, aW, L, l, aX, n, t, aY, N, O, P, aZ, a0, Q int32
	var f, a1, o, u, a2, R, S, T, U, a3, a4, a5, a6, a7, a8, a9 int32
	var V, ba, bb, bc, bd, W, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var d, bn, bo, bp, bq, br, bs, v, bt, X, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, Y, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, Z, aa, bU, ab, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, ac, b7, b8, b9, ca, cb, cc, cd, ce, cf, ad int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, w, cq, cr, cs, ct, ae int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, af, ag int64
	var ah, cI, cJ, cK, cL, cM, ai, aj, ak, cN, cO, cP, cQ, cR, cS, al int64
	var am, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, an, c5, c6 int64
	var ao int64
	var c7, c8, ap, aq, ar, as, c9, da, at, au, db, dc, dd, de, av, aw float64
	var df, dg, dh, di, dj, dk, dl, dm float64
	ax = m.G0
	b = ax - 2880
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ay-(b+816)) < 131073 {
		goto h
	}
	Fn8678(m, b+816)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bo
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto u
	}
	g = x
v:
	if g == 0 {
		h = x
		goto w
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
w:
	if h == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[19])))
	if int32(uint32(p)>>16) != h {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + aB
	z = p & 65535
	A = z << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bq
	c8 = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = c8
x:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+784))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X != 1 {
		goto y
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(ap, aq) != 0 {
		goto c
	}
b:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	Fn10157(m, b+800, b+528, 427536, 4351344)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(Y+-1) {
		goto z
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+800))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto j
	}
d:
	C = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto A
	}
	i = C
B:
	if i == 0 {
		j = C
		goto C
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aK
C:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[20])))
	if int32(uint32(r)>>16) != j {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aL
	E = r & 65535
	F = E << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bR
	da = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = da
D:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	if base.I32_wrap_i64(ab) == 0 {
		goto E
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	Fn9166(m, b+2864, b+400, 427536, b+384, 4351632, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO == 0 {
		goto F
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	Fn9166(m, b+2864, b+368, 5336, b+352, 4351704, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b6
	ac = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ac+-1) {
		goto G
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+752))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto l
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto H
	}
	G = 0
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto I
	}
	e = G
J:
	if e == 0 {
		k = G
		goto K
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = aU
K:
	if k == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(s)>>16) != k {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aV
	I = s & 65535
	J = 3
	K = I << (uint(J) % 32)
	dc = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(H+K+s&65528)+8)) = dc
	*(*uint8)(unsafe.Add(a, uint32(H+I+K&524224))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < uint32(J) {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	L = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto L
	}
	l = L
M:
	if l == 0 {
		n = L
		goto N
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aX
N:
	if n == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(t)>>16) != n {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aY
	O = t & 65535
	P = O << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cn
	de = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = de
O:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cq
	if 1 < uint64(w+-1) {
		goto P
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto f
	}
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dh))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a5)
R:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	Fn9067(m, b+2864, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 != 72 {
		goto S
	}
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+800))
	af = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(af) != 4 {
		goto T
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	ah = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn9085(m, b+736, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	V = base.B2i32(cI == 1)
U:
	if af != 1 {
		goto q
	}
	if V == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(dj, dk)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(di))
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	cP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	Fn9083(m, b+2864, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
W:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bg == 0 {
		goto X
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
g:
	m.G0 = b + 2880
	return
a:
	return
u:
	g = base.I32_trunc_sat_f64_u(c7)
	goto v
i:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	Fn9162(m, b+2864, b+608, 487888, 4351272)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto x
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bm == 0 {
		goto Y
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto g
y:
	B = base.I32_wrap_i64(v)
	q = base.I32_wrap_i64(X)
	if q&-129 != 67 {
		goto Z
	}
	if B&-129 == 67 {
		goto aa
	}
Z:
	if q != B {
		goto b
	}
	if q != 4 {
		goto ab
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	aD = Fn10146(m, b+592, b+576)
	a = m.M
	if aD == 0 {
		goto c
	}
	goto b
ab:
	if base.I32_trunc_sat_f64_u(ap) == base.I32_trunc_sat_f64_u(aq) {
		goto c
	}
	goto b
aa:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	aE = Fn10130(m, b+560, b+544)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto c
j:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	Fn10157(m, b+784, b+496, 427536, 4351416)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	Fn10157(m, b+768, b+480, 487976, 4351488)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	Fn9870(m, b+2864, b+464, b+448, b+432)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
z:
	if Y == 0 {
		goto d
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	aG = Fn10003(m, b+512)
	a = m.M
	if aG == 0 {
		goto d
	}
	goto j
A:
	i = base.I32_trunc_sat_f64_u(c9)
	goto B
k:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	Fn9162(m, b+2864, b+416, 487888, 4351560)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto D
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aR == 0 {
		goto ad
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	Fn9166(m, b+2864, b+320, 487968, b+304, 4351776, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ce
	goto e
G:
	if ac == 0 {
		goto e
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	aQ = Fn10003(m, b+336)
	a = m.M
	if aQ == 0 {
		goto e
	}
	goto l
I:
	e = base.I32_trunc_sat_f64_u(db)
	goto J
m:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	Fn9166(m, b+2864, b+288, 487888, b+272, 4351848, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto n
L:
	l = base.I32_trunc_sat_f64_u(dd)
	goto M
o:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cp
	Fn9162(m, b+2864, b+256, 151160, 4351920)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
f:
	Q = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ct == 7 {
		goto ae
	}
	f = Q
af:
	if f == 0 {
		o = Q
		goto ag
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = a1
ag:
	if o == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(u)>>16) != o {
		goto r
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	R = c + a2
	S = u & 65535
	T = 3
	U = S << (uint(T) % 32)
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(R+U+u&65528)+8)) = dg
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(T) {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	goto p
P:
	if w == 0 {
		goto f
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	a0 = Fn10003(m, b+240)
	a = m.M
	if a0 != 0 {
		goto p
	}
	goto f
ae:
	f = base.I32_trunc_sat_f64_u(df)
	goto af
r:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	Fn9166(m, b+2864, b+224, 151160, b+208, 4351992, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto s
Q:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	Fn9872(m, b+2864, b+192)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cD
	goto R
S:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bc != 4 {
		goto ah
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	am = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9085(m, b+720, b+160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	W = base.B2i32(cT == 1)
ai:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cU != 1 {
		goto t
	}
	if W == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	dl = *(*float64)(unsafe.Add(a, uint32(b)+736))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(dl, dm)
aj:
	if cS == 0 {
		goto ac
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn9166(m, b+688, b+112, 352, b+96, 4352064, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto W
T:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4607182418800017408
	V = 1
	goto U
q:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	Fn9558(m, b+720, b+64, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto V
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4607182418800017408
	W = 1
	goto ai
t:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	Fn9558(m, b+704, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aj
X:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto g
Y:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto g
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, x, c, g, aA, h, p, aB, y, z, A, aC, B int32
	var q, aD, aE, aF, aG, aH, aI, aJ, C, i, aK, j, r, aL, D, E int32
	var F, aM, aN, aO, aP, aQ, aR, aS, aT, G, e, aU, k, s, aV, H int32
	var I, J, K, aW, L, l, aX, n, t, aY, N, O, P, aZ, a0, Q int32
	var f, a1, o, u, a2, R, S, T, U, a3, a4, a5, a6, a7, a8, a9 int32
	var V, ba, bb, bc, bd, W, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var d, bn, bo, bp, bq, br, bs, v, bt, X, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, Y, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, Z, aa, bU, ab, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, ac, b7, b8, b9, ca, cb, cc, cd, ce, cf, ad int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, w, cq, cr, cs, ct, ae int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, af, ag int64
	var ah, cI, cJ, cK, cL, cM, ai, aj, ak, cN, cO, cP, cQ, cR, cS, al int64
	var am, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, an, c5, c6 int64
	var ao int64
	var c7, c8, ap, aq, ar, as, c9, da, at, au, db, dc, dd, de, av, aw float64
	var df, dg, dh, di, dj, dk, dl, dm float64
	ax = m.G0
	b = ax - 2880
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ay-(b+816)) < 131073 {
		goto h
	}
	Fn8678(m, b+816)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bo
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bp == 7 {
		goto u
	}
	g = x
v:
	if g == 0 {
		h = x
		goto w
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aA
w:
	if h == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(p)>>16) != h {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + aB
	z = p & 65535
	A = z << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bq
	c8 = *(*float64)(unsafe.Add(a, uint32(y+A+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = c8
x:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = v
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+784))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if X != 1 {
		goto y
	}
	if v != 1 {
		goto b
	}
	if base.F64_eq(ap, aq) != 0 {
		goto c
	}
b:
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	Fn10157(m, b+800, b+528, 427536, 4352352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(Y+-1) {
		goto z
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+800))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto j
	}
d:
	C = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto A
	}
	i = C
B:
	if i == 0 {
		j = C
		goto C
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aK
C:
	if j == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(r)>>16) != j {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aL
	E = r & 65535
	F = E << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bR
	da = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = da
D:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	if base.I32_wrap_i64(ab) == 0 {
		goto E
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	Fn9166(m, b+2864, b+400, 427536, b+384, 4352640, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO == 0 {
		goto F
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	Fn9166(m, b+2864, b+368, 487968, b+352, 4352712, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b6
	ac = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ac+-1) {
		goto G
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+752))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto l
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto H
	}
	G = 0
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cf == 7 {
		goto I
	}
	e = G
J:
	if e == 0 {
		k = G
		goto K
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	k = aU
K:
	if k == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(s)>>16) != k {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aV
	I = s & 65535
	J = 3
	K = I << (uint(J) % 32)
	dc = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(H+K+s&65528)+8)) = dc
	*(*uint8)(unsafe.Add(a, uint32(H+I+K&524224))) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < uint32(J) {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	L = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto L
	}
	l = L
M:
	if l == 0 {
		n = L
		goto N
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aX
N:
	if n == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[27])))
	if int32(uint32(t)>>16) != n {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aY
	O = t & 65535
	P = O << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cn
	de = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = de
O:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cq
	if 1 < uint64(w+-1) {
		goto P
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto f
	}
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	dh = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dh))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a5)
R:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	Fn9067(m, b+2864, b+176)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 != 72 {
		goto S
	}
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*float64)(unsafe.Add(a, uint32(b)+800))
	af = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(af) != 4 {
		goto T
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	ah = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	Fn9085(m, b+736, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	V = base.B2i32(cI == 1)
U:
	if af != 1 {
		goto q
	}
	if V == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	dk = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_add(dj, dk)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(di))
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	cP = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	Fn9083(m, b+2864, b+32, b+16, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
W:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bg == 0 {
		goto X
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
g:
	m.G0 = b + 2880
	return
a:
	return
u:
	g = base.I32_trunc_sat_f64_u(c7)
	goto v
i:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	Fn9162(m, b+2864, b+608, 151160, 4352280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto x
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bm == 0 {
		goto Y
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto g
y:
	B = base.I32_wrap_i64(v)
	q = base.I32_wrap_i64(X)
	if q&-129 != 67 {
		goto Z
	}
	if B&-129 == 67 {
		goto aa
	}
Z:
	if q != B {
		goto b
	}
	if q != 4 {
		goto ab
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	aD = Fn10146(m, b+592, b+576)
	a = m.M
	if aD == 0 {
		goto c
	}
	goto b
ab:
	if base.I32_trunc_sat_f64_u(ap) == base.I32_trunc_sat_f64_u(aq) {
		goto c
	}
	goto b
aa:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	aE = Fn10130(m, b+560, b+544)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto c
j:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	Fn10157(m, b+784, b+496, 427536, 4352424)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	Fn10157(m, b+768, b+480, 487976, 4352496)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	Fn9870(m, b+2864, b+464, b+448, b+432)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
z:
	if Y == 0 {
		goto d
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	aG = Fn10003(m, b+512)
	a = m.M
	if aG == 0 {
		goto d
	}
	goto j
A:
	i = base.I32_trunc_sat_f64_u(c9)
	goto B
k:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	Fn9162(m, b+2864, b+416, 151160, 4352568)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto D
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aR == 0 {
		goto ad
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cc
	Fn9166(m, b+2864, b+320, 5336, b+304, 4352784, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ce
	goto e
G:
	if ac == 0 {
		goto e
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	aQ = Fn10003(m, b+336)
	a = m.M
	if aQ == 0 {
		goto e
	}
	goto l
I:
	e = base.I32_trunc_sat_f64_u(db)
	goto J
m:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	Fn9166(m, b+2864, b+288, 151160, b+272, 4352856, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto n
L:
	l = base.I32_trunc_sat_f64_u(dd)
	goto M
o:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cp
	Fn9162(m, b+2864, b+256, 487888, 4352928)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
f:
	Q = 0
	df = *(*float64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ct == 7 {
		goto ae
	}
	f = Q
af:
	if f == 0 {
		o = Q
		goto ag
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	o = a1
ag:
	if o == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[28])))
	if int32(uint32(u)>>16) != o {
		goto r
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	R = c + a2
	S = u & 65535
	T = 3
	U = S << (uint(T) % 32)
	dg = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(R+U+u&65528)+8)) = dg
	*(*uint8)(unsafe.Add(a, uint32(R+S+U&524224))) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < uint32(T) {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
	goto p
P:
	if w == 0 {
		goto f
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	a0 = Fn10003(m, b+240)
	a = m.M
	if a0 != 0 {
		goto p
	}
	goto f
ae:
	f = base.I32_trunc_sat_f64_u(df)
	goto af
r:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	Fn9166(m, b+2864, b+224, 487888, b+208, 4353000, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto s
Q:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cB
	Fn9872(m, b+2864, b+192)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cD
	goto R
S:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if bc != 4 {
		goto ah
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	am = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	Fn9085(m, b+720, b+160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	W = base.B2i32(cT == 1)
ai:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cU != 1 {
		goto t
	}
	if W == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	dl = *(*float64)(unsafe.Add(a, uint32(b)+736))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(dl, dm)
aj:
	if cS == 0 {
		goto ac
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn9166(m, b+688, b+112, 352, b+96, 4353072, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto W
T:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4607182418800017408
	V = 1
	goto U
q:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	Fn9558(m, b+720, b+64, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto V
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4607182418800017408
	W = 1
	goto ai
t:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	Fn9558(m, b+704, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aj
X:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto g
Y:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	goto g
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var aN, b, aO, aP, f, E, j, h, aQ, F, g, G, aR, aS, H, o int32
	var I, r, aT, aU, aV, aW, aX, aY, s, aZ, a0, a1, a2, a3, a4, a5 int32
	var x, J, K, y, a6, z, t, A, p, a7, a8, a9, L, N, ba, bb int32
	var bc, bd, be, bf, O, P, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, Q, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var c, R, S, T, k, U, V, W, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, X, bL, bM, bN, bO, bP, bQ, Y, Z, bR, bS, bT, bU, aa, bV int64
	var l, i, ab, ac, bW, bX, bY, bZ, b0, b1, ad, b2, b3, u, ae, b4 int64
	var b5, b6, b7, b8, b9, ca, af, cb, cc, cd, ce, ag, cf, cg, ah, ch int64
	var ci, ai, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aj, ct, cu, cv int64
	var cw, cx, cy, ak, al, cz, cA, cB, cC, am, cD, cE, an, ao, cF, cG int64
	var ap, aq, cH, cI, cJ, cK, cL, cM, cN, cO, d, ar, B, cP, as, cQ int64
	var cR, cS, at, C, cT, au, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, D, c6, av, c7, c8, aw, ax, ay, n, az, aA, c9, q float64
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, e, aK, da, v, aL, db, dc float64
	var w, aM, dd float64
	_, _ = aV, a2
	aN = m.G0
	b = aN - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aO-(b+1040)) < 131073 {
		goto h
	}
	Fn8678(m, b+1040)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 3
	j = Fn10114(m, l1, E)
	a = m.M
	h = f + j
	c3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = c3
	R = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(R)
	if uint32(base.I32_wrap_i64(R)) < uint32(E) {
		goto s
	}
	Fn10056(m, j)
	a = m.M
s:
	c4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = c4
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(S)
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto t
	}
	Fn10056(m, j)
	a = m.M
t:
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = k
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = k
	V = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	Fn8869(m, b+1024, b+688, b+672, b+656)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = c5
	W = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto u
	}
	Fn10056(m, j)
	a = m.M
u:
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bH
	F = 3
	Fn9120(m, b+944, F)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = f + base.I32_trunc_sat_f64_u(D)
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = c6
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bI)
	av = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = av
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bJ)
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bK)
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = c7
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if G != 0 {
		goto v
	}
	aR = Fn10115(m, 501376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aR)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	Fn9394(m, b+816, b+640, 2304672, b+624)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
w:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bQ
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	H = 0
	Z = Y & 4294967295
	if Z != 7 {
		s = H
		goto e
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	o = base.I32_trunc_sat_f64_u(c8)
	I = f + o
	r = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if r == 0 {
		s = o
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	aT = Fn9094(m, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		s = o
		goto e
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, _consts[30]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aW+aX+r*24)+22)))
	if aY == 0 {
		goto x
	}
	s = o
e:
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	Fn8826(m, b+976, b+592)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a0 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(aw))))
	x = a0
	J = H
	K = s
	ax = aw
	y = 65536
y:
	a6 = *(*int32)(unsafe.Add(a, _consts[31]))
	if x == 0 {
		aK = D
		goto z
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	z = f + base.I32_trunc_sat_f64_u(ax)
	ay = *(*float64)(unsafe.Add(a, uint32(l10)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	t = 0
	A = f
	p = J + f + 4
	l = bV
	n = D
A:
	if y != 65536 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(a7) <= uint32(t) {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(a8) <= uint32(t) {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int64)(unsafe.Add(a, uint32(A+a9)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
g:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bX
D:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f+K)+6)))
	if y == bc {
		goto d
	}
	if Z != 7 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, _consts[31]))
	if bd == a6 {
		goto d
	}
E:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	Fn9434(m, b+800, b+576, b+560)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ad+-1) {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto d
	}
	d = l
	e = n
b:
	Q = t + 1
	if x != Q {
		t = Q
		A = A + 8
		p = p + 12
		l = d
		n = e
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	aK = e
z:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aK
	ar = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if base.B2i32(ar == 0) == 0 {
		goto G
	}
	v = float64(1)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = v
	aL = float64(0)
	if base.F64_gt(v, aL)|base.F64_lt(v, aL) != 0 {
		goto I
	}
	B = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = B
	cP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cP
	if B == 0 {
		goto i
	}
	if B != 7 {
		goto J
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto i
	}
J:
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = Fn10113(m, bt+4300, j)
	a = m.M
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bu)
	cQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn9892(m, b+816, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
I:
	at = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if base.B2i32(at == 0) == 0 {
		goto K
	}
	w = float64(1)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = w
	aM = float64(0)
	if base.F64_gt(w, aM)|base.F64_lt(w, aM) != 0 {
		goto M
	}
	C = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	cT = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cT
	if C == 0 {
		goto j
	}
	if C != 7 {
		goto N
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(dd) == 0 {
		goto j
	}
N:
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = Fn10113(m, bw+4301, j)
	a = m.M
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bx)
	cU = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	Fn9892(m, b+816, b+48, b+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
M:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto O
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	Fn10004(m, l0, b+16, b)
	a = m.M
P:
	m.G0 = b + 3088
	return
a:
	return
v:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(G)
	goto w
x:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, _consts[30]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+a4+r*24)+8))
	x = a1
	J = a5 + 8
	K = o
	ax = av
	y = r
	goto y
f:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	goto g
B:
	N = 4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p+N))))
	if ba&N == 0 {
		d = l
		e = n
		goto b
	}
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	if ab == 5 {
		d = l
		e = n
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ab
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bb)
	goto D
C:
	if i&4398046511104 != 0 {
		L = b + 816
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
d:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = f + O
	c9 = *(*float64)(unsafe.Add(a, uint32(P)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c9
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(P)+80)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ca
	Fn9933(m, b+784, b+528, b+512, b+496, b+480, b+464)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(O)
	af = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(af+-1) {
		goto Q
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto k
	}
l:
	if 1 < uint64(aa+-1) {
		goto R
	}
	aF = float64(0)
	if base.F64_gt(ay, aF)|base.F64_lt(ay, aF) == 1 {
		goto m
	}
c:
	d = 37
	e = q
	goto b
F:
	if ad == 0 {
		d = l
		e = n
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	bf = Fn10003(m, b+544)
	a = m.M
	if bf == 0 {
		d = l
		e = n
		goto b
	}
	goto d
k:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ce
	Fn8778(m, b+752, b+432)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ag+-1) {
		goto S
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto n
	}
o:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cs
	Fn8871(m, b+816, b+320, b+304)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
Q:
	if af == 0 {
		goto l
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	bh = Fn10003(m, b+448)
	a = m.M
	if bh == 0 {
		goto l
	}
	goto k
n:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ci
	ai = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	Fn9303(m, b+912, b+400, b+384, -130334799)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = co
	Fn9870(m, b+816, b+368, b+352, b+336)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
S:
	if ag == 0 {
		goto o
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cg
	bi = Fn10003(m, b+416)
	a = m.M
	if bi == 0 {
		goto o
	}
	goto n
m:
	cv = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cy
	Fn9900(m, b+896, b+272, b+256)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(ak+-1) {
		goto T
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto p
	}
	goto c
R:
	aj = 37
	if aa == 0 {
		d = aj
		e = q
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	bm = Fn10003(m, b+288)
	a = m.M
	if bm == 0 {
		d = aj
		e = q
		goto b
	}
	goto m
p:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	Fn8778(m, b+720, b+224)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(am+-1) {
		goto U
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto q
	}
r:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	Fn8871(m, b+816, b+112, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
T:
	al = 37
	if ak == 0 {
		d = al
		e = q
		goto b
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	bo = Fn10003(m, b+240)
	a = m.M
	if bo == 0 {
		d = al
		e = q
		goto b
	}
	goto p
q:
	an = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn9303(m, b+816, b+192, b+176, -130334799)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	Fn9870(m, b+816, b+160, b+144, b+128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
U:
	if am == 0 {
		goto r
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	bp = Fn10003(m, b+208)
	a = m.M
	if bp == 0 {
		goto r
	}
	goto q
G:
	da = *(*float64)(unsafe.Add(a, uint32(l8)))
	v = base.F64_convert_i32_u(base.B2i32(ar == 7) & base.B2i32(base.I32_trunc_sat_f64_u(da) == 0))
	goto H
j:
	Fn10017(m, 42, 97192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 97192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dc = *(*float64)(unsafe.Add(a, uint32(l9)))
	w = base.F64_convert_i32_u(base.B2i32(at == 7) & base.B2i32(base.I32_trunc_sat_f64_u(dc) == 0))
	goto L
O:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto P
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aP, b, aQ, aR, aS, aT, c, O, w, d, P, aU, aV, Q, aW, aX int32
	var x, aY, aZ, a0, R, a1, g, a2, k, f, a3, a4, a5, S, a6, T int32
	var n, a7, o, y, a8, U, V, W, a9, ba, X, bb, Y, p, bc, q int32
	var z, bd, Z, aa, ab, be, bf, ac, bg, ad, r, bh, s, A, bi, ae int32
	var af, ag, bj, bk, ah, bl, ai, t, bm, u, B, bn, aj, ak, al, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, am, bz, bA, bB int32
	var e, an, bC, bD, bE, bF, h, bG, C, ao, bH, bI, D, bJ, bK, E int64
	var i, ap, aq, bL, bM, l, bN, ar, as, bO, bP, at, bQ, bR, au, bS int64
	var bT, av, bU, bV, aw, bW, bX, ax, bY, bZ, ay, b0, b1, az, b2, b3 int64
	var b4, b5, aA, aB, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var F, G, ci, cj, ck, cl, cm, cn, co, cp, H, I, cq, cr, cs, ct int64
	var cu, cv, cw, cx, J, K, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, aC, aD, aE, aF, aG, aH, aI, j, aJ, cL, cM, cN, cO int64
	var cP, aK int64
	var cQ, cR, aL, cS, L, N, cT, aM, aN, v, aO, cU, cV, cW, cX, cY float64
	var cZ, c0, c1, c2 float64
	aP = m.G0
	b = aP - 3040
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aQ-(b+928)) < 131073 {
		goto i
	}
	Fn8678(m, b+928)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	if an == 72 {
		goto t
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bD
	Fn9115(m, b+912, b+672)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	Fn10116(m, b+656)
	a = m.M
t:
	aT = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	O = base.I32_trunc_sat_f64_u(cQ)
	w = c + O
	d = aT
c:
	if an != 72 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if P <= d {
		goto e
	}
	if uint32(P) <= uint32(d) {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aU) <= uint32(d) {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+aV+d<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	L = base.F64_reinterpret_i64(h)
	D = 1
j:
	v = L
	g = d + 1
	l = D
f:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	Fn10157(m, b+3024, b+576, 139696, 5924544)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ar
	aO = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aO
	k = base.I32_wrap_i64(ar)
	if k|128 != 195 {
		goto b
	}
	f = c + base.I32_trunc_sat_f64_u(aO)
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch a3 + -5 {
	case 0:
		goto w
	default:
	case 3:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	}
b:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cF
	Fn10157(m, b+864, b+96, 139696, 5924976)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if cG&4294967167 != 67 {
		goto A
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cI
k:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4693644508515008512
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4681425292198150144
	am = b + 3024
	Fn10143(m, am, 3, b+688)
	a = m.M
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aG
	aH = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aI
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = j
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9118(m, am, b+64, b+48, b+32, b+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b))) = cM
	Fn10015(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if cN != 0 {
		goto B
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cP
	Fn9116(m, b+3024, b+608)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
C:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 3040
	return
u:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	Fn9207(m, b+3024, b+640)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	N = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	x = c + base.I32_trunc_sat_f64_u(cT)
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aY) < 3 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(aZ) <= 2 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+a0)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
h:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(aq+-1) {
		goto E
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		v = N
		g = d
		l = E
		goto f
	}
	goto e
d:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(O)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	Fn9424(m, b+3024, b+592, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	L = cS
	D = bI
	goto j
v:
	if h&4398046511104 == 0 {
		goto F
	}
	Q = b + 3024
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	cR = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	aL = cR
	C = bG
G:
	if base.I32_wrap_i64(C) != 0 {
		L = aL
		D = C
		goto j
	}
	goto d
F:
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	C = int64(uint64(h)>>43) & 255
	goto G
g:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	goto h
D:
	if i&4398046511104 != 0 {
		R = b + 800
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
E:
	if aq == 0 {
		v = N
		g = d
		l = E
		goto f
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bM
	a1 = Fn10003(m, b+624)
	a = m.M
	if a1 != 0 {
		goto e
	}
	v = N
	g = d
	l = E
	goto f
l:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cy
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	Fn9876(m, b+3024, b+512, b+496, b+480, b+464)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d = g
	goto c
m:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cx
	Fn9162(m, b+3024, b+528, 872112, 5924904)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto l
n:
	H = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cq
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cv
	Fn9876(m, b+3024, b+400, b+384, b+368, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = g
	goto c
o:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	Fn9162(m, b+3024, b+416, 872200, 5924832)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto n
p:
	F = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = F
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cn
	Fn9876(m, b+3024, b+288, b+272, b+256, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = g
	goto c
q:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	Fn9162(m, b+3024, b+304, 872160, 5924760)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto p
r:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aA
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	Fn10157(m, b+832, b+176, 664648, 5924688)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cf
	Fn9876(m, b+3024, b+160, b+144, b+128, b+112)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	d = g
	goto c
s:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	Fn9162(m, b+3024, b+192, 872064, 5924616)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto r
x:
	if k != 195 {
		goto H
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ah = bj
I:
	if ah != 116 {
		goto b
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	az = 4693591388359491584
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	bl = Fn10130(m, b+560, b+544)
	a = m.M
	if bl == 0 {
		goto b
	}
	ai = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto J
	}
	t = ai
K:
	if t == 0 {
		u = ai
		goto L
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bm
L:
	if u == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+5924904+u<<2&28)))
	if int32(uint32(B)>>16) != u {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aj = c + bn
	ak = B & 65535
	al = ak << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = b3
	c1 = *(*float64)(unsafe.Add(a, uint32(aj+al+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = c1
	goto l
z:
	if k != 195 {
		goto M
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = be
N:
	if ac != 112 {
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	ax = 4693593930980130816
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aw
	bg = Fn10130(m, b+448, b+432)
	a = m.M
	if bg == 0 {
		goto b
	}
	ad = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto O
	}
	r = ad
P:
	if r == 0 {
		s = ad
		goto Q
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bh
Q:
	if s == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+5924832+s<<2&28)))
	if int32(uint32(A)>>16) != s {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ae = c + bi
	af = A & 65535
	ag = af << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bZ
	cZ = *(*float64)(unsafe.Add(a, uint32(ae+ag+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cZ
	goto n
w:
	if k != 195 {
		goto R
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	X = a9
S:
	if X != 115 {
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = au
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	av = 4688349878990929920
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	bb = Fn10130(m, b+336, b+320)
	a = m.M
	if bb == 0 {
		goto b
	}
	Y = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto T
	}
	p = Y
U:
	if p == 0 {
		q = Y
		goto V
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bc
V:
	if q == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+5924760+q<<2&28)))
	if int32(uint32(z)>>16) != q {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + bd
	aa = z & 65535
	ab = aa << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bV
	cX = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cX
	goto p
y:
	if k != 195 {
		goto W
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	S = a4
X:
	if S != 105 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = as
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bP
	at = 4693956494939389952
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	a6 = Fn10130(m, b+224, b+208)
	a = m.M
	if a6 == 0 {
		goto b
	}
	T = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto Y
	}
	n = T
Z:
	if n == 0 {
		o = T
		goto aa
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a7
aa:
	if o == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+5924616+o<<2&28)))
	if int32(uint32(y)>>16) != o {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + a8
	V = y & 65535
	W = V << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bR
	cV = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cV
	goto r
W:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	S = a5
	goto X
Y:
	n = base.I32_trunc_sat_f64_u(cU)
	goto Z
R:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	X = ba
	goto S
T:
	p = base.I32_trunc_sat_f64_u(cW)
	goto U
M:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ac = bf
	goto N
O:
	r = base.I32_trunc_sat_f64_u(cY)
	goto P
H:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ah = bk
	goto I
J:
	t = base.I32_trunc_sat_f64_u(c0)
	goto K
A:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	Fn9072(m, b+3024, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aL, b, aM, aN, aO, aP, B, aQ, aR, C, aS, c, D, f, aT, g int32
	var p, aU, E, F, G, aV, aW, H, h, aX, i, q, aY, I, J, K int32
	var aZ, a0, e, a1, L, a2, N, a3, a4, a5, a6, a7, r, O, P, Q int32
	var R, a8, a9, ba, bb, bc, bd, be, bf, S, bg, bh, bi, bj, bk, T int32
	var j, bl, k, s, bm, U, V, W, bn, X, bo, bp, bq, br, bs, l int32
	var Y, bt, bu, bv, bw, bx int32
	var d, Z, aa, by, bz, ab, bA, bB, bC, bD, bE, bF, ac, ad, bG, bH int64
	var bI, bJ, bK, bL, ae, af, bM, bN, t, bO, ag, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, u, ah, bX, bY, ai, bZ, b0, aj, ak, al, b1, b2, b3 int64
	var b4, am, an, b5, b6, b7, v, ao, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, w, ci, cj, ap, aq, ck, cl, cm, cn, ar, as, co, cp, cq int64
	var n, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, x, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, y, at, au, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, av, cW, aw, ax, ay, az, cX, cY, cZ, c0, aA, aB int64
	var c1, c2, c3, c4, c5, c6, c7, c8 int64
	var aC, aD, c9, da, db, dc, dd, de, aE, aF, aG, df, z, A, dg, aH float64
	var aI, dh, o, aJ, aK, di, dj, dk float64
	aL = m.G0
	b = aL - 3072
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aM-(b+992)) < 131073 {
		goto d
	}
	Fn8678(m, b+992)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aO != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
o:
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	aa = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	Fn9906(m, b+848, b+736, b+720)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(ab+-1) {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		c = B
		goto e
	}
	l = B
b:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(l1)
	Y = l + l1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	dk = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	cW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	Fn10157(m, b+3056, b+144, 376, 3181992)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	Fn8763(m, b+768, b+128)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ay
	az = 4688546279255441408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	cX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	Fn9218(m, b+3056, b+112, b+96, b+80)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c8
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		m.G0 = b + 3072
		return
	}
a:
	return
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto r
	}
	f = D
s:
	if f == 0 {
		g = D
		goto t
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aT
t:
	if g == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[32])))
	if int32(uint32(p)>>16) != g {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aU
	F = p & 65535
	G = F << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bD
	da = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = da
u:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	Fn9881(m, b+976, b+672, b+656)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	H = 0
	db = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto v
	}
	h = H
w:
	if h == 0 {
		i = H
		goto x
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aX
x:
	if i == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[33])))
	if int32(uint32(q)>>16) != i {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aY
	J = q & 65535
	K = J << 3
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bJ
	dc = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = dc
y:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ae
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bN
	Fn9881(m, b+944, b+624, b+608)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bO
	ag = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ag
	e = base.I32_wrap_i64(ag)
	if uint32(e+-80) < 12 {
		goto h
	}
	if e == 195 {
		goto h
	}
	if e != 72 {
		goto z
	}
h:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bQ
	ai = t
A:
	if e != 72 {
		goto B
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a3 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(de))))
	aF = base.F64_convert_i32_u(a3)
C:
	aG = float64(0)
	if base.F64_le(aF, aG) == 0 {
		goto i
	}
	v = 0
	z = aG
	r = 0
j:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = z
	O = 0
	P = O
	Q = O
	ao = ai
	R = r
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if a8 == 0 {
		goto E
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cb
	Fn9166(m, b+3056, b+464, 127912, b+448, 3181632, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cd
	if Q == 0 {
		goto F
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cf
	Fn9207(m, b+3056, b+352)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ch
	S = P
G:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bg == 0 {
		goto H
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	Fn9166(m, b+3056, b+336, 135528, b+320, 3181704, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if (base.B2i32(ao != 0)|S)&1 == 0 {
		goto I
	}
	Fn10117(m)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	Fn9116(m, b+3056, b+304)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
I:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	Fn10157(m, b+3056, b+288, 127912, 3181776)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cB
	if 1 < uint64(x+-1) {
		goto J
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 0
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if br == 0 {
		goto q
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	Fn9166(m, b+3056, b+176, 127960, b+160, 3181920, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cV
	l = c
	goto b
p:
	if ab == 0 {
		aQ = *(*int32)(unsafe.Add(a, _consts[0]))
		l = aQ
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	aR = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn10003(m, b+704)
	a = m.M
	if aS == aR {
		l = C
		goto b
	}
	c = C
	goto e
r:
	f = base.I32_trunc_sat_f64_u(c9)
	goto s
f:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bF
	Fn9162(m, b+3056, b+688, 244960, 3181488)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto u
v:
	h = base.I32_trunc_sat_f64_u(db)
	goto w
g:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bL
	Fn9162(m, b+3056, b+640, 277120, 3181560)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto y
z:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bS
	Fn9115(m, b+912, b+592)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bU
	Fn10116(m, b+576)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bW
	dd = *(*float64)(unsafe.Add(a, uint32(b)+912))
	L = base.I32_trunc_sat_f64_u(dd)
	u = *(*int64)(unsafe.Add(a, uint32(b)+920))
	ah = u & 4294967295
	if ah != 0 {
		goto L
	}
	if L == 0 {
		ai = u
		goto A
	}
L:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bY
	Fn9207(m, b+880, b+560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = 1
	P = base.B2i32(ah == 0) | base.B2i32(L != 0)
	Q = N
	ao = u
	R = N
	goto D
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	Fn9878(m, b+3056, b+496, b+480)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	df = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	v = b7
	z = df
	r = 1
	goto j
M:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	a5 = Fn10149(m, b+528, b+512)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 2 <= uint32(a5) {
		goto i
	}
	v = ak
	z = float64(0)
	r = 0
	goto j
B:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	Fn9872(m, b+3056, b+544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aE
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = al
	if aj != al {
		goto M
	}
	aF = aE
	goto C
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	A = float64(0)
	w = 0
	if R == 0 {
		n = w
		o = A
		goto c
	}
	if e != 72 {
		goto N
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dg))))
	aI = base.F64_convert_i32_u(bb)
O:
	if base.F64_le(aI, float64(1)) == 0 {
		goto m
	}
	n = w
	o = A
c:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = o
	S = 0
	goto G
m:
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	Fn9878(m, b+3056, b+384, b+368)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	n = cq
	o = dh
	goto c
P:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cn
	bd = Fn10149(m, b+416, b+400)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if uint32(bd) < 2 {
		n = w
		o = A
		goto c
	}
	goto m
N:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cj
	Fn9872(m, b+3056, b+432)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = aH
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aq
	if ap != aq {
		goto P
	}
	aI = aH
	goto O
k:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cF
	T = 0
	di = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto Q
	}
	j = T
R:
	if j == 0 {
		k = T
		goto S
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bl
S:
	if k == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[34])))
	if int32(uint32(s)>>16) != k {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	U = c + bm
	V = s & 65535
	W = V << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	y = cH
	X = U + W + s&65528 + 8
T:
	dj = *(*float64)(unsafe.Add(a, uint32(X)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	at = 4681860698802749440
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	Fn9876(m, b+896, b+240, b+224, b+208, b+192)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto K
J:
	if x == 0 {
		goto l
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	bk = Fn10003(m, b+272)
	a = m.M
	if bk == 0 {
		goto l
	}
	goto k
Q:
	j = base.I32_trunc_sat_f64_u(di)
	goto R
n:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	Fn9162(m, b+3056, b+256, 245008, 3181848)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	y = cK
	X = b + 3056
	goto T
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, w, f, y, k, aq, e, ar, z, as, at, A, au int32
	var av, B, aw, ax, C, ay, az, aA, aB, D, aC, aD, aE, aF, E, aG int32
	var aH, aI, aJ, l, d, aK, aL, aM, F, aN, aO, G, aP, aQ, H, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ int32
	var c, a0, a1, I, a2, a3, a4, a5, a6, a7, J, a8, a9, ba, K, bb int64
	var bc, bd, L, be, N, h, O, P, bf, Q, bg, n, bh, bi, bj, bk int64
	var R, S, o, bl, bm, bn, bo, p, T, bp, bq, br, bs, bt, q, bu int64
	var bv, bw, bx, by, bz, bA, bB, r, bC, bD, bE, bF, U, bG, bH, bI int64
	var V, bJ, bK, W, bL, bM, X, bN, s, Y, Z, bO, bP, bQ, bR, t int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, aa, ab, ac, b0, b1, b2, u, b3 int64
	var b4, b5, b6, v, b7, b8, ad, j, ae, af, ag, ah, b9, ca, x, i int64
	var ai, aj, ak, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, al, am, cq, cr, cs float64
	var ct, cu, cv, g float64
	an = m.G0
	b = an - 3680
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ao-(b+1632)) < 131073 {
		goto e
	}
	Fn8678(m, b+1632)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a1
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w&-129 != 67 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	y = base.I32_trunc_sat_f64_u(cf)
	k = f + y
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(aq) {
		goto h
	}
	e = f + l1
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	z = f + ar
	I = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	cg = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	Fn10157(m, b+1568, b+432, 6328, 3670224)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	A = f + at
	ch = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = ch
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a4
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a5
	ci = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = ci
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a7
	J = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = J
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	Fn10157(m, b+1488, b+416, 221328, 3670296)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	B = f + av
	cj = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cj
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ba
	K = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	Fn10157(m, b+1168, b+400, 221328, 3670368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	C = f + ax
	cl = *(*float64)(unsafe.Add(a, uint32(C)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ck
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bd
	cm = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = cm
	L = int64(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	Fn10157(m, b+1360, b+384, 129600, 3670440)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if az == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aA != 0 {
		goto j
	}
i:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = N
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = P
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bf
	if base.I32_wrap_i64(P) != 0 {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(y)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	Fn9424(m, b+1344, b+368, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
k:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	Fn9870(m, b+1168, b+352, b+336, b+320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	Fn9876(m, b+1328, b+304, b+288, b+272, b+256)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	E = f + aF
	cn = *(*float64)(unsafe.Add(a, uint32(E)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cn
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	br = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	Fn9876(m, b+1296, b+240, b+224, b+208, b+192)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	Fn9933(m, b+1280, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	Fn9881(m, l0, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
l:
	m.G0 = b + 3680
	return
a:
	return
b:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4689213133057687552
	Fn10143(m, b+1584, 3, b+960)
	a = m.M
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	ak = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cc
	Fn9118(m, b+944, b+864, b+848, b+832, b+816)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ce
	Fn10015(m, b+800)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g = float64(2856)
	goto b
h:
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = j
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	af = 4689212583301873664
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j
	ah = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9118(m, b+1248, b+64, b+48, b+32, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	Fn10015(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	switch w {
	case 0:
		goto o
	case 1:
		g = float64(216)
		goto b
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	}
	if w == 195 {
		goto m
	}
q:
	g = float64(111656)
	goto b
g:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bF
	Fn8719(m, b+1168, b+880)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_eq(co, float64(0)) != 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = U
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	Fn9900(m, b+1264, b+784, b+768)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(V+-1) {
		goto u
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto d
	}
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = u
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	Fn9870(m, b+1600, b+512, b+496, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = v
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	Fn9881(m, l0, b+464, b+448)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto l
j:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aB)))
	if h == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = O
		*(*int64)(unsafe.Add(a, uint32(b)+1168)) = O
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		D = b + 1168
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
d:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	F = l + aM
	W = int64(*(*uint8)(unsafe.Add(a, uint32(F)+48)))
	cq = *(*float64)(unsafe.Add(a, uint32(F)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	Fn10157(m, b+1568, b+736, 6328, 3670512)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	G = l + aO
	cr = *(*float64)(unsafe.Add(a, uint32(G)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cr
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bM
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cs
	X = int64(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = X
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bN
	Fn10157(m, b+1488, b+720, 221328, 3670584)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = ct
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	H = l + aQ
	cu = *(*float64)(unsafe.Add(a, uint32(H)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = cu
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = s
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(H)+80)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	Fn9876(m, b+1408, b+704, b+688, b+672, b+656)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bZ
	Fn9933(m, b+1168, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ab
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	Fn9901(m, b+1168, b+560, b+544, b+528)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
u:
	if V == 0 {
		goto d
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	aL = Fn10003(m, b+752)
	a = m.M
	if aL != 0 {
		goto f
	}
	goto d
r:
	g = float64(96632)
	goto b
s:
	g = float64(96616)
	goto b
t:
	g = float64(96600)
	goto b
o:
	g = float64(536)
	goto b
p:
	g = float64(96584)
	goto b
}
func Fn3376(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var az, a, aA, aB, C, e, D, w, d, x, aC, E, f, aD, aE, F int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, g, h, G, aO, H, i, aP int32
	var aQ, I, aR, aS, aT, y, aU, aV, aW, aX, aY, aZ, a0, a1, j, k int32
	var J, a2, K, l, a3, a4, a5, a6, L, a7 int32
	var c, a8, a9, ba, n, N, bb, O, P, Q, o, bc, bd, p, be, bf int64
	var bg, bh, bi, bj, R, bk, bl, bm, S, T, U, bn, bo, bp, V, W int64
	var X, Y, Z, aa, bq, br, bs, bt, bu, bv, ab, bw, bx, by, bz, q int64
	var ac, bA, bB, bC, bD, r, bE, bF, bG, bH, ad, ae, s, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, af, bQ, ag, ah, ai, aj, ak, bR, bS, bT, al int64
	var am, an, ao, ap, aq, bU, bV, bW, bX, bY, bZ, ar, b0, b1, b2, b3 int64
	var b4, b5, b6, as, at, t, b7, b8, u, au, av, b9, ca, cb, cc, cd int64
	var ce, cf, cg, v, aw, ch, ci, cj, ck, cl int64
	var z, A, ax, cm, cn, co, cp, cq, cr, cs, ct, cu, B, ay, cv, cw float64
	var cx, cy, cz float64
	az = m.G0
	a = az - 3520
	m.G0 = a
	if 33030144 <= uint32(a+1456) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(b, _consts[4]))
	if uint32(aA-(a+1456)) < 131073 {
		goto c
	}
	Fn8678(m, a+1456)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	C = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	D = Fn10106(m, C, 2)
	b = m.M
	w = e + D
	*(*int32)(unsafe.Add(b, uint32(w))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(D)
	d = e + l1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	z = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = base.I64_extend_i32_u(x) & 255
	A = base.F64_convert_i32_u(l1)
	if 1 < uint32((x+-1)&255) {
		goto h
	}
	ax = float64(0)
	if base.F64_gt(z, ax)|base.F64_lt(z, ax) == 1 {
		goto d
	}
e:
	cq = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = cq
	R = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = R
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bk
	Fn10157(m, a+1392, a+800, 268120, 4120872)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bm
	Fn10157(m, a+3504, a+784, 433736, 4120944)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = cr
	S = 4688679320162402304
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = S
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = U
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bp
	Fn9870(m, a+1264, a+768, a+752, a+736)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aK == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = W
	X = 4691225651653378048
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = Y
	Fn9303(m, a+3504, a+720, a+704, 451046371)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bt
	Fn9870(m, a+3504, a+688, a+672, a+656)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
j:
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	i = e + H
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(i)+176)))
	cs = *(*float64)(unsafe.Add(b, uint32(i)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bz
	ct = *(*float64)(unsafe.Add(b, uint32(i)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 37
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(H)
	ac = int64(*(*uint8)(unsafe.Add(b, uint32(i)+464)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ac
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bA
	Fn9881(m, a+1360, a+592, a+576)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = A
	aQ = *(*int32)(unsafe.Add(b, uint32(d)))
	I = e + aQ
	bB = int64(*(*uint8)(unsafe.Add(b, uint32(I)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bB
	cu = *(*float64)(unsafe.Add(b, uint32(I)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = cu
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bD
	Fn10157(m, a+1312, a+560, 368, 4121016)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = r
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bH
	Fn9870(m, a+1296, a+544, a+528, a+512)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ad
	ae = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ae
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = s
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ad
	Fn9933(m, a+1424, a+496, a+480, a+464, a+448, a+432)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	B = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = base.I64_extend_i32_u(y) & 255
	if 1 < uint32((y+-1)&255) {
		goto l
	}
	ay = float64(0)
	if base.F64_gt(B, ay)|base.F64_lt(B, ay) == 1 {
		goto f
	}
b:
	a6 = *(*int32)(unsafe.Add(b, uint32(d)))
	L = e + a6
	cz = *(*float64)(unsafe.Add(b, uint32(L)+184))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = cz
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = v
	aw = int64(*(*uint8)(unsafe.Add(b, uint32(L)+192)))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a))) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cl
	Fn9876(m, l0, a+48, a+32, a+16, a)
	b = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		m.G0 = a + 3520
		return
	}
a:
	return
d:
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	f = e + E
	ba = int64(*(*uint8)(unsafe.Add(b, uint32(f)+176)))
	cm = *(*float64)(unsafe.Add(b, uint32(f)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ba
	cn = *(*float64)(unsafe.Add(b, uint32(f)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 37
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(E)
	N = int64(*(*uint8)(unsafe.Add(b, uint32(f)+464)))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = N
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bb
	Fn9881(m, a+1360, a+944, a+928)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = O
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = A
	aE = *(*int32)(unsafe.Add(b, uint32(d)))
	F = e + aE
	P = int64(*(*uint8)(unsafe.Add(b, uint32(F)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = O
	co = *(*float64)(unsafe.Add(b, uint32(F)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = A
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = co
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	cp = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = cp
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = o
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Q
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = o
	Fn9870(m, a+1280, a+912, a+896, a+880)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = p
	be = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bj
	Fn9876(m, a+1424, a+864, a+848, a+832, a+816)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto k
h:
	if x&255 == 0 {
		goto e
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = a9
	aC = Fn10003(m, a+960)
	b = m.M
	if aC == 0 {
		goto e
	}
	goto d
i:
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	g = Fn10049(m, aN, 72)
	b = m.M
	h = e + g
	*(*int64)(unsafe.Add(b, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = g + 16
	G = 0
	*(*int32)(unsafe.Add(b, uint32(h))) = G
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bv
	Fn10109(m, g, G, a+640)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(g)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ab
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = by
	Fn8742(m, a+3504, a+624, a+608)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
f:
	cv = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = cv
	af = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = af
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bQ
	Fn10157(m, a+3504, a+400, 268120, 4121088)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ag
	Fn10157(m, a+3504, a+384, 433736, 4121160)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = cw
	ai = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ak
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bT
	Fn9870(m, a+1248, a+368, a+352, a+336)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aY == 0 {
		goto m
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = am
	an = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	Fn9303(m, a+3504, a+320, a+304, -378767545)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bX
	Fn9870(m, a+3504, a+288, a+272, a+256)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	l = e + K
	b3 = int64(*(*uint8)(unsafe.Add(b, uint32(l)+368)))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b3
	cx = *(*float64)(unsafe.Add(b, uint32(l)+360))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(K)
	b4 = int64(*(*uint8)(unsafe.Add(b, uint32(l)+160)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = b4
	cy = *(*float64)(unsafe.Add(b, uint32(l)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = cy
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b6
	Fn10157(m, a+3504, a+192, 368, 4121232)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = at
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = as
	Fn9870(m, a+1344, a+176, a+160, a+144)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = u
	au = 4683517662825807872
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = av
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ce
	Fn9933(m, a+3504, a+128, a+112, a+96, a+80, a+64)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cg
	goto b
l:
	if y&255 == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bP
	aU = Fn10003(m, a+416)
	b = m.M
	if aU == 0 {
		goto b
	}
	goto f
m:
	a1 = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	j = Fn10049(m, a1, 72)
	b = m.M
	k = e + j
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = j + 16
	J = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = J
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bZ
	Fn10109(m, j, J, a+240)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(k))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(j)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ar
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b2
	Fn9301(m, a+3504, a+224, a+208)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aG, b, aH, aI, aJ, aK, K, e, g, aL, h, u, aM, L, N, O int32
	var aN, aO, aP, P, i, aQ, j, v, aR, Q, R, S, aS, aT, aU, aV int32
	var T, f, k, aW, l, w, aX, U, V, W, aY, aZ, X, n, a0, o int32
	var x, a1, Y, Z, aa, a2, a3, a4, ab, a5, a6, ac, a7, d, ad, p int32
	var a8, q, y, a9, ae, af, ag, ba, bb, ah, r, bc, s, z, bd, ai int32
	var aj, ak, be, bf, t, al, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br int32
	var c, bs, bt, A, bu, bv, bw, bx, by, bz, bA, bB, am, an, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ao, ap, bO, bP, bQ, bR int64
	var B, bS, bT, bU, bV, bW, bX, bY, bZ, C, D, aq, ar, b0, b1, b2 int64
	var b3, b4, b5, as, at, b6, b7, b8, b9, E, ca, cb, cc, cd, ce, cf int64
	var cg, ch, F, G, au, av, ci, cj, ck, cl, cm, cn, aw, ax, co, cp int64
	var ay, cq, cr, cs, az, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, aA int64
	var H, aB, c3, c4, c5, c6, I, aC, c7, c8, c9, da, J, aD, db, dc float64
	var dd, de, df, aE, aF float64
	aG = m.G0
	b = aG - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aH-(b+928)) < 131073 {
		goto e
	}
	Fn8678(m, b+928)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bt
	Fn10157(m, b+2976, b+736, 149920, 3870672)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = H
	if 1 < uint64(A+-1) {
		goto r
	}
	aB = float64(0)
	if base.F64_gt(H, aB)|base.F64_lt(H, aB) == 1 {
		goto f
	}
b:
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	Fn10157(m, b+2976, b+576, 149944, 3870960)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = I
	if 1 < uint64(B+-1) {
		goto s
	}
	aC = float64(0)
	if base.F64_gt(I, aC)|base.F64_lt(I, aC) == 1 {
		goto g
	}
c:
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b9
	Fn10157(m, b+2976, b+432, 153848, 3871176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	E = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = J
	if 1 < uint64(E+-1) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = float64(0)
	if base.F64_gt(J, aD)|base.F64_lt(J, aD) == 1 {
		d = ab
		goto h
	}
	t = ab
d:
	al = t + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	df = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	cq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cq
	Fn10157(m, b+896, b+288, 445112, 3871392)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if bh != 6 {
		goto u
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	Fn8778(m, b+752, b+176)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(az+-1) {
		goto v
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto i
	}
j:
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	Fn10157(m, b+848, b+48, 169440, 3871608)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	Fn9870(m, b+2976, b+32, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
k:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto w
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
x:
	m.G0 = b + 2992
	return
a:
	return
f:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bx
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if by == 7 {
		goto y
	}
	g = K
z:
	if g == 0 {
		h = K
		goto A
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = aL
A:
	if h == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[36])))
	if int32(uint32(u)>>16) != h {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	L = e + aM
	N = u & 65535
	O = N << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bz
	c4 = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = c4
B:
	am = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	Fn10157(m, b+864, b+688, 149920, 3870816)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	Fn9870(m, b+2976, b+672, b+656, b+640)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bK == 7 {
		goto C
	}
	i = P
D:
	if i == 0 {
		j = P
		goto E
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e+i)+6)))
	j = aQ
E:
	if j == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(v)>>16) != j {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+i)+12))
	Q = e + aR
	R = v & 65535
	S = R << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bL
	c6 = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = c6
F:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	Fn9881(m, b+2976, b+608, b+592)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
r:
	if A == 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bv
	aK = Fn10003(m, b+720)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto f
y:
	g = base.I32_trunc_sat_f64_u(c3)
	goto z
l:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	Fn9162(m, b+2976, b+704, 444072, 3870744)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto B
C:
	i = base.I32_trunc_sat_f64_u(c5)
	goto D
m:
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bN
	Fn9162(m, b+2976, b+624, 444040, 3870888)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto F
g:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bV
	T = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bW == 7 {
		goto G
	}
	k = T
H:
	if k == 0 {
		l = T
		goto I
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(f+k)+6)))
	l = aW
I:
	if l == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+l<<2&28)+uint32(_consts[38])))
	if int32(uint32(w)>>16) != l {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+k)+12))
	U = f + aX
	V = w & 65535
	W = V << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bX
	c8 = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = c8
J:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = C
	aq = 4684392049447796736
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = D
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aq
	Fn9870(m, b+2976, b+528, b+512, b+496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	X = 0
	c9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b2 == 7 {
		goto K
	}
	n = X
L:
	if n == 0 {
		o = X
		goto M
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f+n)+6)))
	o = a0
M:
	if o == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != o {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+n)+12))
	Y = f + a1
	Z = x & 65535
	aa = Z << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b3
	da = *(*float64)(unsafe.Add(a, uint32(Y+aa+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = da
N:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = as
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b7
	Fn9881(m, b+2976, b+464, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
s:
	if B == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	aV = Fn10003(m, b+560)
	a = m.M
	if aV == 0 {
		goto c
	}
	goto g
G:
	k = base.I32_trunc_sat_f64_u(c7)
	goto H
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	Fn9162(m, b+2976, b+544, 444072, 3871032)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto J
K:
	n = base.I32_trunc_sat_f64_u(c9)
	goto L
o:
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	Fn9162(m, b+2976, b+480, 444040, 3871104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto N
h:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cd
	ad = 0
	db = *(*float64)(unsafe.Add(a, uint32(l3)))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ce == 7 {
		goto O
	}
	p = ad
P:
	if p == 0 {
		q = ad
		goto Q
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = a8
Q:
	if q == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[40])))
	if int32(uint32(y)>>16) != q {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	ae = d + a9
	af = y & 65535
	ag = af << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cf
	dc = *(*float64)(unsafe.Add(a, uint32(ae+ag+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = dc
R:
	F = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	au = 4684526189866385408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = G
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	Fn9870(m, b+2976, b+384, b+368, b+352)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ah = 0
	dd = *(*float64)(unsafe.Add(a, uint32(l3)))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ck == 7 {
		goto S
	}
	r = ah
T:
	if r == 0 {
		s = ah
		goto U
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bc
U:
	if s == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[41])))
	if int32(uint32(z)>>16) != s {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ai = d + bd
	aj = z & 65535
	ak = aj << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cl
	de = *(*float64)(unsafe.Add(a, uint32(ai+ak+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = de
V:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cp
	Fn9881(m, b+2976, b+320, b+304)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = d
	goto d
t:
	if E == 0 {
		a5 = *(*int32)(unsafe.Add(a, _consts[0]))
		t = a5
		goto d
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	a6 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn10003(m, b+416)
	a = m.M
	if a7 == a6 {
		t = ac
		goto d
	}
	d = ac
	goto h
O:
	p = base.I32_trunc_sat_f64_u(db)
	goto P
p:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ch
	Fn9162(m, b+2976, b+400, 444072, 3871248)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto R
S:
	r = base.I32_trunc_sat_f64_u(dd)
	goto T
q:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cn
	Fn9162(m, b+2976, b+336, 444040, 3871320)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto V
u:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	Fn10157(m, b+816, b+272, 96720, 6221328)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	Fn10157(m, b+800, b+256, 169440, 6221400)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	Fn9876(m, b+880, b+240, b+224, b+208, b+192)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto k
i:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cw
	Fn10157(m, b+848, b+144, 96720, 3871464)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
	Fn10157(m, b+832, b+128, 169440, 3871536)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	Fn9876(m, b+2976, b+112, b+96, b+80, b+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto k
v:
	if az == 0 {
		goto j
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cu
	bi = Fn10003(m, b+160)
	a = m.M
	if bi == 0 {
		goto j
	}
	goto i
w:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	goto x
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ba, b, bb, bc, R, c, i, bd, j, C, be, S, T, U, bf, bg int32
	var V, k, bh, l, D, bi, W, X, Y, bj, bk, bl, Z, aa, ab, ac int32
	var n, bm, o, E, bn, ad, ae, af, bo, ag, ah, p, bp, q, F, bq int32
	var ai, aj, ak, br, al, g, r, bs, e, am, bt, bu, bv, bw, bx, by int32
	var bz, bA, an, s, bB, t, G, bC, ao, ap, aq, bD, ar, u, bE, v int32
	var H, bF, as, at, au, bG, bH, bI, bJ, av, w, bK, x, I, bL, aw int32
	var ax, ay, bM, az, y, bN, z, J, bO, aA, aB, aC, bP, bQ, bR, bS int32
	var aD, A, bT, B, K, bU, aE, aF, aG, bV, bW, bX, bY, bZ int32
	var d, b0, b1, b2, b3, aH, aI, b4, b5, b6, b7, b8, b9, L, ca, aJ int64
	var cb, cc, aK, cd, ce, cf, cg, ch, ci, cj, ck, aL, aM, cl, cm, cn int64
	var co, cp, cq, N, cr, cs, ct, cu, cv, cw, aN, cx, cy, cz, cA, cB int64
	var cC, cD, cE, aO, aP, aQ, cF, O, aR, aS, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, aT, aU, cS, cT, cU, cV, aV, aW, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, aX, aY, c4, c5, c6, c7, aZ, a0, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, a1, a2, dk, dl, a3 int64
	var dm, dn, do, dp, dq, f, a4, P, a5, a6, Q, a7, dr, ds, dt, du float64
	var h, dv, a8, a9, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF float64
	ba = m.G0
	b = ba - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(bb-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto s
	}
	i = R
t:
	if i == 0 {
		j = R
		goto u
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bd
u:
	if j == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[42])))
	if int32(uint32(C)>>16) != j {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	S = c + be
	T = C & 65535
	U = T << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	dn = *(*float64)(unsafe.Add(a, uint32(S+U+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dn
v:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	Fn9881(m, b+576, b+504, b+488)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	V = 0
	do = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto w
	}
	k = V
x:
	if k == 0 {
		l = V
		goto y
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bh
y:
	if l == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(D)>>16) != l {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	W = c + bi
	X = D & 65535
	Y = X << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
	dp = *(*float64)(unsafe.Add(a, uint32(W+Y+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dp
z:
	L = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	ca = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ca
	if base.I32_wrap_i64(L) != 4 {
		goto A
	}
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	cb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	aK = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	Fn9070(m, b+704, 6, b+440, b+424)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Q = dq
B:
	a7 = float64(0)
	if base.F64_gt(Q, a7)|base.F64_lt(Q, a7) != 1 {
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cg
	ac = 0
	dr = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto C
	}
	n = ac
D:
	if n == 0 {
		o = ac
		goto E
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bm
E:
	if o == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[44])))
	if int32(uint32(E)>>16) != o {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ad = c + bn
	ae = E & 65535
	af = ae << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	ds = *(*float64)(unsafe.Add(a, uint32(ad+af+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ds
F:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	ag = c + l1
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cl
	dt = *(*float64)(unsafe.Add(a, uint32(ag)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = dt
	ah = 0
	du = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto G
	}
	p = ah
H:
	if p == 0 {
		q = ah
		goto I
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bp
I:
	if q == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[45])))
	if int32(uint32(F)>>16) != q {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ai = c + bq
	aj = F & 65535
	ak = aj << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	al = ai + ak + F&65528 + 8
	N = cn
J:
	h = *(*float64)(unsafe.Add(a, uint32(al)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cs
	g = b + 544
	r = b + 376
	bs = m.G0
	e = bs - 48
	m.G0 = e
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if am == 6 {
		goto K
	}
	if am != 33 {
		goto L
	}
	ct = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cu
	Fn8721(m, e+32, e+16)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cw
	Fn8779(m, g, e)
	a = m.M
i:
	m.G0 = e + 48
	aN = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(aN+-1) {
		goto M
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	i = base.I32_trunc_sat_f64_u(dm)
	goto t
d:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b3
	Fn9162(m, b+576, b+520, 264504, 3009624)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto v
w:
	k = base.I32_trunc_sat_f64_u(do)
	goto x
e:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	Fn9162(m, b+576, b+472, 244056, 3009696)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto z
A:
	if L == 1 {
		Z = b + 720
		goto N
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ce
	Fn9067(m, b+576, b+456)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Z = b + 576
N:
	f = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
P:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	a6 = base.F64_convert_i32_u(ab & 256)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = a6
	Q = a6
	goto B
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		aa = 0
		goto Q
	}
	a4 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), a4)), f)
	if base.F64_lt(P, float64(0)) != 0 {
		goto R
	}
	a5 = P
S:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
Q:
	ab = aa
	goto P
R:
	a5 = base.F64_add(P, a4)
	goto S
f:
	an = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto T
	}
	s = an
U:
	if s == 0 {
		t = an
		goto V
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bB
V:
	if t == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[46])))
	if int32(uint32(G)>>16) != t {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ao = c + bC
	ap = G & 65535
	aq = ap << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
	dx = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dx
W:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	ar = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto X
	}
	u = ar
Y:
	if u == 0 {
		v = ar
		goto Z
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bE
Z:
	if v == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[47])))
	if int32(uint32(H)>>16) != v {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	as = c + bF
	at = H & 65535
	au = at << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cT
	dz = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dz
aa:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn10157(m, b+672, b+168, 262960, 3010128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bI == 0 {
		goto ab
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	Fn9166(m, b+656, b+152, 245768, b+136, 3010200, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	av = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto ac
	}
	w = av
ad:
	if w == 0 {
		x = av
		goto ae
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bK
ae:
	if x == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[48])))
	if int32(uint32(I)>>16) != x {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aw = c + bL
	ax = I & 65535
	ay = ax << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c1
	dB = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dB
af:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aX
	az = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 7 {
		goto ag
	}
	y = az
ah:
	if y == 0 {
		z = az
		goto ai
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = bN
ai:
	if z == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[49])))
	if int32(uint32(J)>>16) != z {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aA = c + bO
	aB = J & 65535
	aC = aB << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c5
	dD = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dD
aj:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	Fn10157(m, b+576, b+88, 262944, 3010416)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c9
	bR = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if bR == 0 {
		goto ak
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	Fn9166(m, b+576, b+72, 245552, b+56, 3010488, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = df
	aD = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dg == 7 {
		goto al
	}
	A = aD
am:
	if A == 0 {
		B = aD
		goto an
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = bT
an:
	if B == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[50])))
	if int32(uint32(K)>>16) != B {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aE = c + bU
	aF = K & 65535
	aG = aF << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dh
	dF = *(*float64)(unsafe.Add(a, uint32(aE+aG+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = dF
q:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	Fn9881(m, b+576, b+24, b+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 2784
	return
C:
	n = base.I32_trunc_sat_f64_u(dr)
	goto D
g:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ck
	Fn9162(m, b+576, b+408, 264488, 3009768)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto F
G:
	p = base.I32_trunc_sat_f64_u(du)
	goto H
h:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	Fn9162(m, b+576, b+392, 245536, 3009840)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	al = b + 576
	N = cq
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	dv = *(*float64)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+base.I32_trunc_sat_f64_u(dv))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[51]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(bv)>>4) & 1)
	goto i
L:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto i
j:
	Fn9120(m, b+624, 8)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cA
	Fn10157(m, b+608, b+344, 376, 3009912)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cE
	Fn9306(m, b+576, b+328, b+312)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aO = N + -1
	if 3 < uint64(aO) {
		goto b
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto ao
	}
	aP = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aP) {
		goto ap
	}
	aQ = aP
aq:
	O = aQ
r:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	cG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aS
	Fn9895(m, b+592, b+296, b+280, b+264, 1, b+536)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	Fn9870(m, b+576, b+248, b+232, b+216)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto f
M:
	if aN == 0 {
		goto k
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cy
	bw = Fn10003(m, b+360)
	a = m.M
	if bw == 0 {
		goto k
	}
	goto j
b:
	O = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto r
ao:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	cF = Fn9997(m, h)
	a = m.M
	O = cF
	goto r
ap:
	aQ = 9221120237041090560
	goto aq
T:
	s = base.I32_trunc_sat_f64_u(dw)
	goto U
l:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	Fn9162(m, b+576, b+200, 245536, 3009984)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto W
X:
	u = base.I32_trunc_sat_f64_u(dy)
	goto Y
m:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	Fn9162(m, b+576, b+184, 245536, 3010056)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto aa
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	w = base.I32_trunc_sat_f64_u(dA)
	goto ad
n:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	Fn9162(m, b+576, b+120, 245536, 3010272)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto af
ag:
	y = base.I32_trunc_sat_f64_u(dC)
	goto ah
o:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	Fn9162(m, b+576, b+104, 245536, 3010344)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto aj
al:
	A = base.I32_trunc_sat_f64_u(dE)
	goto am
p:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	Fn9162(m, b+576, b+40, 264528, 3010560)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, u int32
	var e, d, ap, v, aq, ar, as, w, l, at, au, x, av, aw, ax, ay int32
	var y, n, az, aA, z, f, aB, aC, A, aD, aE, B, g, aF, aG, C int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var c, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, i, j, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, D, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, E, F int64
	var G, bx, by, bz, bA, bB, H, I, bC, bD, J, bE, K, L, bF, bG int64
	var N, O, bH, bI, bJ, bK, bL, bM, bN, P, bO, bP, bQ, bR, o, bS int64
	var bT, k, p, bU, bV, Q, bW, bX, bY, bZ, b0, b1, b2, R, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var S, T, U, h, V, W, X, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, Y, Z, cB, cC int64
	var q, r, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aa, s, t, cN float64
	var cO float64
	ab = m.G0
	b = ab - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ac-(b+1184)) < 131073 {
		goto c
	}
	Fn8678(m, b+1184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aS
	Fn10157(m, b+1152, b+800, 97528, 5412336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aU
	af = Fn10129(m, b+784, 98528, 19)
	a = m.M
	if af != 0 {
		goto g
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aW
	ag = Fn10129(m, b+640, 97848, 23)
	a = m.M
	if ag != 0 {
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	ah = Fn10129(m, b+624, 98552, 18)
	a = m.M
	if ah == 0 {
		goto i
	}
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	Fn10157(m, b+1136, b+608, 111736, 5414352)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	Fn10157(m, b+1104, b+592, 214592, 5414424)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	Fn10157(m, b+1088, b+576, 128032, 5414496)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if i == 0 {
		goto j
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if i != 7 {
		j = i
		r = q
		goto d
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		j = i
		r = q
		goto d
	}
j:
	j = 7
	r = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = j
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	Fn10157(m, b+3280, b+560, 135208, 5414568)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	Fn10157(m, b+3280, b+544, 135192, 5414640)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	Fn10157(m, b+3280, b+528, 135176, 5414712)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	Fn10157(m, b+1040, b+512, 127048, 5414784)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	u = 7
	Fn9120(m, b+1024, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	d = e + base.I32_trunc_sat_f64_u(cH)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681507205814419456
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cI
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bk)
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cJ
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(bj)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cD
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cE
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = cF
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = cG
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	if v != 0 {
		goto k
	}
	aq = Fn10115(m, 708240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aq)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	Fn9394(m, b+3280, b+496, 2467608, b+480)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
l:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn10157(m, b+1120, b+464, 434760, 5414856)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bu
	w = 0
	l = Fn10106(m, w, 2)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	Fn10109(m, l, w, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+l))) = 1
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l)
	F = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	Fn9876(m, b+1072, b+432, b+416, b+400, b+384)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bD
	Fn9878(m, b+1008, b+368, b+352)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	x = e + l1
	J = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1120)))
	cK = *(*float64)(unsafe.Add(a, uint32(x)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	Fn10157(m, b+3280, b+336, 487464, 5414928)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = K
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	Fn10157(m, b+3280, b+320, 103928, 5415000)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	Fn9881(m, b+1056, b+304, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bJ&4294967167 != 67 {
		goto m
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bL
n:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bO
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4694331978160275456
	y = b + 3280
	Fn10143(m, y, 3, b+896)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	n = Fn10106(m, 0, 2)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	Fn10157(m, y, b+256, 214592, 5415072)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = o
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aa
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		goto b
	}
o:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bT
	Fn10157(m, b+3280, b+240, 128032, 5415144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if k == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if k != 7 {
		p = k
		t = s
		goto e
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		p = k
		t = s
		goto e
	}
b:
	p = 7
	t = float64(0)
e:
	z = 3
	Fn9120(m, b+3280, z)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bV
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	f = e + base.I32_trunc_sat_f64_u(cN)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(p)
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aB)
	aC = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if A != 0 {
		goto p
	}
	aD = Fn10115(m, 708376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(aD)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	Fn9394(m, b+3280, b+224, 2467680, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b0
	Fn10112(m, n, 0, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+n))) = 1
	B = 3
	Fn9120(m, b+3280, B)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	g = e + base.I32_trunc_sat_f64_u(cO)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bP)
	aF = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aF)
	aG = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694331565843415040
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cM
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if C != 0 {
		goto r
	}
	aH = Fn10115(m, 708416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aH)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	Fn9394(m, b+3280, b+176, 2467752, b+160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
s:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	Fn9876(m, b+3280, b+144, b+128, b+112, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
t:
	m.G0 = b + 3296
	return
a:
	return
g:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cq
	Fn10157(m, b+1120, b+768, 455472, 5412408)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cu
	Fn5831(m, b+1088, b, b+752, b+736)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cx
	Fn9870(m, b+1072, b+720, b+704, b+688)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cC
	Fn9878(m, l0, b+672, b+656)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
i:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cg&4294967167 != 67 {
		goto u
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ci
f:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4694332802793996288
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	Fn10143(m, b+1104, 3, b+816)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = h
	V = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	Fn9118(m, b+3280, b+64, b+48, b+32, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	Fn10015(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(v)
	goto l
m:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bN
	Fn9072(m, b+3280, b+272)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(A)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(C)
	goto s
u:
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	Fn9072(m, b+3280, b+80)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, ad, ae, af, ag, ah, f, p, k, d, q, ai, aj, r, ak int32
	var l, al, am, an, s, ao, ap, aq, j, ar, as, at, au, av, aw, ax int32
	var ay, az, t, u, aA, aB, aC, v, g, w, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, x, e, y, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, z, A, B, C, D, aV, aW, aX, aY, h, aZ, a0, a1, a2, i int64
	var E, F, a3, a4, a5, a6, a7, G, H, a8, I, a9, n, o, J, K int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, L, N, O, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, P, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Q, bP, bQ int64
	var bR, bS, bT, bU, bV, R, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, S, T, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, U, V, co, cp, cq, cr, cs, ct int64
	var cu, cv, W, X, cw, cx, cy, Y, cz, Z, cA, cB, cC, cD, cE, aa float64
	var ab float64
	ac = m.G0
	b = ac - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ad-(b+1152)) < 131073 {
		goto i
	}
	Fn8678(m, b+1152)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	A = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = A
	B = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	Fn9121(m, l0, b+704, b+688, b+672)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = C
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if D == 72 {
		goto l
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aW
	Fn9115(m, b+1136, b+656)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aY
	Fn10116(m, b+640)
	a = m.M
l:
	ah = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	p = base.I32_trunc_sat_f64_u(cu)
	k = f + p
	d = ah
j:
	if D != 72 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q <= d {
		goto b
	}
	if uint32(q) <= uint32(d) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ai) <= uint32(d) {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aj+d<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = H
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a8
	if base.I32_wrap_i64(H) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(p)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a9
	Fn9424(m, b+1104, b+576, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	j = d + 1
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	Fn10157(m, b+816, b+560, 128032, 5871264)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	Fn10157(m, b+1072, b+544, 128016, 5871336)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	Fn10157(m, b+1056, b+528, 222232, 5871408)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bf
	Fn10157(m, b+1024, b+512, 128032, 5871480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	Fn10157(m, b+1008, b+496, 128016, 5871552)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	Fn10157(m, b+992, b+480, 222240, 5871624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if base.I32_wrap_i64(L) != 4 {
		goto p
	}
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = N
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	bk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	Fn9070(m, b+816, 1, b+448, b+432)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+824)))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Y = cx
	u = ay
q:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bp
	Fn10157(m, b+976, b+416, 128032, 5871696)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	Fn10157(m, b+960, b+400, 128016, 5871768)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bt
	Fn10157(m, b+816, b+384, 45288, 5871840)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	v = 3
	Fn9120(m, b+944, v)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = f + base.I32_trunc_sat_f64_u(Z)
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = cA
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = Y
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cz
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	if w != 0 {
		goto r
	}
	aD = Fn10115(m, 861440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aD)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	Fn9394(m, b+816, b+368, 2568624, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
s:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	Fn10157(m, b+928, b+336, 128032, 5871912)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	Fn10157(m, b+816, b+320, 128040, 5871984)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	cB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	Fn10157(m, b+912, b+304, 128032, 5872056)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	Fn10157(m, b+816, b+288, 222304, 5872128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	cC = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	Fn10157(m, b+896, b+272, 128032, 5872200)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	Fn10157(m, b+816, b+256, 222320, 5872272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	x = 4
	Fn9120(m, b+880, x)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = f + base.I32_trunc_sat_f64_u(cE)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bO)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cB
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cC
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cD
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	if y != 0 {
		goto t
	}
	aL = Fn10115(m, 861480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aL)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	Fn9394(m, b+816, b+240, 2568696, b+224)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
u:
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bV
	Fn8778(m, b+720, b+208)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(R+-1) {
		goto v
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto f
	}
k:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	Fn6060(m, b+816, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	Fn10157(m, b+816, b+48, 97528, 5873064)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = V
	co = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn8759(m, b+816, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		cs = *(*int64)(unsafe.Add(a, uint32(b)+824))
		*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
		ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
		*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ct
		d = j
		goto j
	}
a:
	return
c:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	goto d
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if a5 != 0 {
		goto w
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto x
	}
w:
	Fn10117(m)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a7
	Fn9116(m, b+816, b+592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
x:
	m.G0 = b + 3200
	return
m:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	Fn9207(m, b+816, b+624)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a2
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	l = f + base.I32_trunc_sat_f64_u(cv)
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(al) < 3 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(am) <= 2 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+an)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(F+-1) {
		goto z
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+784))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		j = d
		goto e
	}
	goto b
n:
	if h&4398046511104 != 0 {
		r = b + 816
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
g:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	goto h
y:
	if i&4398046511104 != 0 {
		s = b + 784
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
z:
	if F == 0 {
		j = d
		goto e
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	ao = Fn10003(m, b+608)
	a = m.M
	if ao == 0 {
		j = d
		goto e
	}
	goto b
p:
	if L == 1 {
		t = b + 992
		goto A
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bn
	Fn9067(m, b+816, b+464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	t = b + 816
A:
	cy = *(*float64)(unsafe.Add(a, uint32(t)))
	Y = base.F64_add(cy, float64(-1))
	u = 1
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(w)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(y)
	goto u
f:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	Fn10157(m, b+1040, b+176, 3128, 5872344)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn6060(m, b+816, b+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	Fn10157(m, b+816, b+144, 97528, 5872992)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = T
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn9876(m, b+816, b+128, b+112, b+96, b+80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ch
	d = j
	goto j
v:
	if R == 0 {
		goto k
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bX
	aN = Fn10003(m, b+192)
	a = m.M
	if aN == 0 {
		goto k
	}
	goto f
	goto f
}
func Fn7538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aq, b, ar, as, at, g, d, c, f, au, h, av, aw, ax, ay, az int32
	var aA, A, aB, o, aC, B, aD, aE, aF, aG, p, aH, aI, C, aJ, aK int32
	var aL, D, aM, q, aN, aO, E, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, F, G, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc int32
	var e, H, I, J, bd, K, L, be, bf, bg, r, bh, bi, bj, bk, N int64
	var bl, bm, bn, s, bo, bp, bq, br, bs, bt, O, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, t, bL, bM, P int64
	var Q, i, R, u, bN, bO, S, T, j, U, v, bP, bQ, V, W, k int64
	var X, l, w, x, y, Y, Z, aa, z, bR, bS, ab, ac, n, ad, ae int64
	var bT, af, ag, ah, ai, bU, bV, aj, ak, al, bW, bX, bY, bZ, b0, am int64
	var b1, b2, b3, b4, an, b5, ao, b6, b7, b8, b9, ca, cb, ap float64
	aq = m.G0
	b = aq - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ar-(b+1312)) < 131073 {
		goto b
	}
	Fn8678(m, b+1312)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	at = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, at, 19)
	a = m.M
	c = g + d
	b1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = b1
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	b2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = b2
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	au = Fn10113(m, f+4724, d)
	a = m.M
	h = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = base.F64_convert_i32_u(au)
	Fn10056(m, d)
	a = m.M
	av = Fn10113(m, f+4728, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = base.F64_convert_i32_u(av)
	Fn10056(m, d)
	a = m.M
	aw = Fn10113(m, f+4732, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(aw)
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4680877185651703808
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4680878285163331584
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4680880484186587136
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4680881583698214912
	Fn10056(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 4680882683209842688
	Fn10056(m, d)
	a = m.M
	ax = Fn9364(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(ax)
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	Fn10157(m, b+1200, b+768, 96544, 2325624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = b3
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	aA = Fn10113(m, f+4712, d)
	a = m.M
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(aA)
	Fn10056(m, d)
	a = m.M
	aB = Fn10113(m, f+4716, d)
	a = m.M
	Fn9120(m, b+1264, 2)
	a = m.M
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	o = g + base.I32_trunc_sat_f64_u(b4)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = base.F64_convert_i32_u(aB)
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aC)
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	if B != 0 {
		goto f
	}
	aD = Fn10115(m, 536168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aD)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	be = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bg
	Fn9394(m, b+1200, b+752, 2325912, b+736)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	Fn7539(m, b+1280, d, b+720, b+704)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn10113(m, f+4717, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	an = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = an
	Fn9120(m, b+1200, 2)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bk
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	p = g + base.I32_trunc_sat_f64_u(b5)
	aH = 6
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = an
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aI)
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	if C != 0 {
		goto h
	}
	aJ = Fn10115(m, 536224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aJ)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bn
	Fn9394(m, b+1200, b+688, 2325984, b+672)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	Fn7539(m, b+1248, d, b+656, b+640)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	D = 2
	Fn9120(m, b+1296, D)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = br
	aM = Fn10113(m, f+4718, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	ao = base.F64_convert_i32_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ao
	Fn9120(m, b+1200, D)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bt
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	q = g + base.I32_trunc_sat_f64_u(b6)
	aN = 6
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = ao
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aO)
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	if E != 0 {
		goto j
	}
	aP = Fn10115(m, 536704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aP)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	Fn9394(m, b+1200, b+624, 2326776, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
k:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	Fn7540(m, b+1200, d, b+592, b+576)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	Fn7541(m, b+1200, d, b+560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bG
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aT == 0 {
		goto l
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	Fn9166(m, b+1200, b+544, 96504, b+528, 4462512, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	Fn9881(m, b+1200, b+512, b+496)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Q
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	Fn7542(m, b+1200, d, b+480, b+464, b+448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	R = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = b7
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	Fn9881(m, b+1200, b+432, b+416)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = T
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	Fn7542(m, b+1200, d, b+400, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	U = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = b8
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = v
	Fn9881(m, b+1200, b+352, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = W
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	Fn7542(m, b+1200, d, b+320, b+304, b+288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = b9
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = w
	x = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn7543(m, b+1200, b+272, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = ca
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	F = 0
	G = Fn10106(m, F, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+G))) = F
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(G)
	a2 = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(a2)
	Fn10056(m, d)
	a = m.M
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	Fn9881(m, b+1200, b+176, b+160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ac
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn7542(m, b+1200, d, b+144, b+128, b+112)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = cb
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	a5 = Fn10113(m, f+4730, d)
	a = m.M
	ap = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ap
	ae = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bT
	Fn10157(m, b+1200, b+96, 376, 4464096)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ag
	ah = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn9136(m, b+1200, b+80, b+64, b+48, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn10113(m, f+4731, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(a8)
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	ak = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	Fn9430(m, b+1200, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = ap
	Fn10056(m, d)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == 0 {
		goto r
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
s:
	m.G0 = b + 3360
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(B)
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(C)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(E)
	goto k
l:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto s
}
func Fn7574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, aD, aE, s, d, c, p, aF, t, aG, aH, aI, e, aJ, u int32
	var g, aK, v, aL, aM, aN, aO, w, h, aP, x, aQ, aR, aS, aT, y int32
	var i, aU, z, aV, aW, aX, aY, A, j, aZ, B, a0, a1, a2, a3, C int32
	var k, a4, D, a5, a6, a7, a8, E, l, a9, F, ba, bb, bc, bd, G int32
	var n, be, H, bf, bg, bh, bi, I, o, bj, J, bk, bl, bm, f, bn int32
	var K, bo, bp, L, bq int32
	var N, O, br, bs, bt, P, Q, bu, bv, bw, bx, R, by, bz, bA, S int64
	var T, bB, bC, bD, bE, bF, bG, U, bH, bI, bJ, V, W, bK, bL, bM int64
	var bN, bO, bP, X, bQ, bR, bS, Y, Z, bT, bU, bV, bW, bX, bY, aa int64
	var bZ, b0, b1, ab, ac, b2, b3, b4, b5, b6, b7, ad, b8, b9, ca, ae int64
	var af, cb, cc, cd, ce, cf, cg, ag, ch, ci, cj, ah, ai, ck, cl, cm int64
	var cn, co, cp, aj, cq, cr, cs, ak, al, ct, cu, cv, cw, cx, cy, am int64
	var cz, cA, cB, an, ao, cC, cD, cE, cF, ap, q, cG, aq, ar, r, cH int64
	var as, at int64
	var cI, au, cJ, av, cK, aw, cL, ax, cM, ay, cN, az, cO, aA, cP, aB float64
	var cQ, cR, cS, cT, cU float64
	aC = m.G0
	b = aC - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aD-(b+1152)) < 131073 {
		goto b
	}
	Fn8678(m, b+1152)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	s = 2
	d = Fn10114(m, l1, s)
	a = m.M
	Fn9120(m, b+1136, s)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	p = c + base.I32_trunc_sat_f64_u(cI)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4607182418800017408
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aF)
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if t != 0 {
		goto c
	}
	aG = Fn10115(m, 124720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aG)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	br = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bt
	Fn9394(m, b+1088, b+768, 2101560, b+752)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	Q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bx
	Fn9304(m, b+1088, b+736, b+720, b+704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = Fn10113(m, e+352, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	au = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = au
	u = 2
	Fn9120(m, b+1120, u)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	g = c + base.I32_trunc_sat_f64_u(cJ)
	aK = 1538
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aK)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if v != 0 {
		goto e
	}
	aL = Fn10115(m, 124744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aL)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	by = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
	Fn9394(m, b+1088, b+688, 2101632, b+672)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	T = 4682478074581745664
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	Fn9304(m, b+1088, b+656, b+640, b+624)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn10113(m, e+353, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	av = base.F64_convert_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = av
	w = 2
	Fn9120(m, b+1088, w)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bG
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	h = c + base.I32_trunc_sat_f64_u(cK)
	aP = 1538
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aP)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if x != 0 {
		goto g
	}
	aQ = Fn10115(m, 124776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aQ)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bJ
	Fn9394(m, b+1088, b+608, 2101704, b+592)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	W = 4682479723849187328
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	Fn9304(m, b+1088, b+576, b+560, b+544)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, e+354, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	aw = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	y = 2
	Fn9120(m, b+1088, y)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bP
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	i = c + base.I32_trunc_sat_f64_u(cL)
	aU = 1538
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aU)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = aw
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if z != 0 {
		goto i
	}
	aV = Fn10115(m, 124808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aV)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bS
	Fn9394(m, b+1088, b+528, 2101776, b+512)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	Z = 4682481373116628992
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Z
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	Fn9304(m, b+1088, b+496, b+480, b+464)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn10113(m, e+355, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	ax = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ax
	A = 2
	Fn9120(m, b+1088, A)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	cM = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	j = c + base.I32_trunc_sat_f64_u(cM)
	aZ = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aZ)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ax
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if B != 0 {
		goto k
	}
	a0 = Fn10115(m, 124840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(a0)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn9394(m, b+1088, b+448, 2101848, b+432)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
l:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	ac = 4683220794686308352
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ac
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	Fn9304(m, b+1088, b+416, b+400, b+384)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn10113(m, e+356, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	ay = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ay
	C = 2
	Fn9120(m, b+1088, C)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b7
	cN = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	k = c + base.I32_trunc_sat_f64_u(cN)
	a4 = 1538
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(a4)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	if D != 0 {
		goto m
	}
	a5 = Fn10115(m, 124872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a5)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ad
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	Fn9394(m, b+1088, b+368, 2101920, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
n:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	af = 4683221894197936128
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = af
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ce
	Fn9304(m, b+1088, b+336, b+320, b+304)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn10113(m, e+357, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	az = base.F64_convert_i32_u(a8)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = az
	E = 2
	Fn9120(m, b+1088, E)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cg
	cO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	l = c + base.I32_trunc_sat_f64_u(cO)
	a9 = 1538
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(a9)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if F != 0 {
		goto o
	}
	ba = Fn10115(m, 124904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(ba)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	Fn9394(m, b+1088, b+288, 2101992, b+272)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
p:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	ai = 4683225192732819456
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn9304(m, b+1088, b+256, b+240, b+224)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn10113(m, e+358, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	aA = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aA
	G = 2
	Fn9120(m, b+1088, G)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cp
	cP = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	n = c + base.I32_trunc_sat_f64_u(cP)
	be = 1538
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(be)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	if H != 0 {
		goto q
	}
	bf = Fn10115(m, 124936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bf)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	Fn9394(m, b+1088, b+208, 2102064, b+192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
r:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	al = 4683227391756075008
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = al
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	Fn9304(m, b+1088, b+176, b+160, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn10113(m, e+359, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	aB = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aB
	I = 2
	Fn9120(m, b+1088, I)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cy
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	o = c + base.I32_trunc_sat_f64_u(cQ)
	bj = 1538
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bj)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if J != 0 {
		goto s
	}
	bk = Fn10115(m, 124968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bk)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	Fn9394(m, b+1088, b+128, 2102136, b+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
t:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = an
	ao = 4683229590779330560
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ao
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	Fn9304(m, b+1088, b+96, b+80, b+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = c + d
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	K = c + bn
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(K)+256)))
	cR = *(*float64)(unsafe.Add(a, uint32(K)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ap
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	Fn9881(m, b+1088, b+48, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cS
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	L = c + bp
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(L)+272)))
	cT = *(*float64)(unsafe.Add(a, uint32(L)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ar
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	Fn9881(m, b+1088, b+16, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(as)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cU
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 3200
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(t)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(v)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(x)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(z)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(B)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(D)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(F)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(H)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(J)
	goto t
}
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, b, aL, aM, B, aN, aO, aP, aQ, j, n, J, C, d, K, aR int32
	var aS, L, aT, D, aU, aV, aW, N, aX, aY, o, aZ, O, a0, a1, p int32
	var a2, P, a3, a4, a5, a6, a7, a8, q, a9, Q, ba, bb, r, bc, R int32
	var bd, s, be, S, bf, bg, bh, bi, t, bj, bk, bl, bm, bn int32
	var c, T, U, bo, bp, bq, br, E, bs, bt, V, F, W, bu, X, bv int64
	var bw, bx, by, k, e, bz, bA, bB, bC, f, Y, Z, bD, bE, bF, bG int64
	var bH, aa, u, ab, ac, ad, ae, af, bI, bJ, l, ag, v, ah, bK, bL int64
	var ai, bM, bN, bO, bP, bQ, bR, bS, aj, bT, g, ak, w, bU, bV, bW int64
	var al, bX, bY, bZ, b0, b1, b2, am, an, ao, ap, b3, h, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, aq, ar, cc, as, cd, at, au, av, ce, aw, ax int64
	var cf, cg, x, ch, ci, cj, ck, ay, cl, cm, az, cn, aA, G, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, H int64
	var cx, cy, aB, y, cz, aC, aD, cA, z, cB, i, aE, aF, cC, A, aG float64
	var aH, cD, aI, aJ, cE, cF, I float64
	aK = m.G0
	b = aK - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aL-(b+1088)) < 131073 {
		goto l
	}
	Fn8678(m, b+1088)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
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
	B = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if B < 6 {
		goto b
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cx) == 0) != 0 {
		goto b
	}
	if B|128 == 195 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	U = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	Fn9293(m, b+1072, b+624, b+608)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = E
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	Fn9233(m, l4, b+592, b+576)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = F
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bu
	X = W & 4294967295
	if X == 72 {
		goto t
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	Fn9115(m, b+1040, b+560)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = by
	Fn10116(m, b+544)
	a = m.M
t:
	aQ = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	n = j + l1
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	J = base.I32_trunc_sat_f64_u(cy)
	C = j + J
	aB = base.F64_convert_i32_u(l1)
	d = aQ
	k = E
	y = float64(0)
u:
	if X != 72 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if K <= d {
		goto c
	}
	if uint32(K) <= uint32(d) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(aR) <= uint32(d) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = *(*int64)(unsafe.Add(a, uint32(j+aS+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cc
	if base.I32_wrap_i64(ar) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(J)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	cd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	Fn9424(m, b+992, b+176, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
x:
	t = d + 1
f:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	cD = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = au
	av = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	Fn10157(m, b+960, b+160, 112656, 2921280)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aw
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	Fn9885(m, b+944, b+144, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	ch = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	Fn9870(m, b+816, b+112, b+96, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(ay+-1) {
		goto y
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto m
	}
n:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4663697316467703808
	G = aA
z:
	if k&4294967167 != 67 {
		goto A
	}
	if G&4294967167 != 67 {
		goto g
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn10122(m, b+880, b+16, b)
	a = m.M
B:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+880))
	H = cw
	I = cF
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = I
	d = t
	k = H
	y = I
	goto u
a:
	return
b:
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	goto s
d:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	goto e
c:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if bF != 0 {
		goto D
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	Fn9116(m, b+880, b+496)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
E:
	if k&-129 != 67 {
		goto F
	}
	o = -32
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if aZ != base.I32_trunc_sat_f64_u(y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70]))) = 0
H:
	O = o + 4
	if O != 0 {
		o = O
		goto G
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = y
	aa = 4686475074226618368
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aa
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	Fn9329(m, b+880, b+480, b+464)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ac
	Fn9898(m, b+1056, b+448, b+432, b+416)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	l = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if l&-129 != 67 {
		goto I
	}
	p = -32
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	if a2 != base.I32_trunc_sat_f64_u(z) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))) = 0
K:
	P = p + 4
	if P != 0 {
		p = P
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = z
o:
	ag = 4686475623982432256
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	ah = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	Fn9329(m, b+880, b+400, b+384)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bL
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn10113(m, a5+1129, a4)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(a6)
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	Fn9898(m, b+880, b+368, b+352, b+336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aB
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(n)+32)))
	cB = *(*float64)(unsafe.Add(a, uint32(n)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	Fn10157(m, b+1024, b+320, 6328, 2921352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	ak = g & -129
	if ak != 67 {
		goto L
	}
	q = -32
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	if a9 != base.I32_trunc_sat_f64_u(i) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70]))) = 0
N:
	Q = q + 4
	if Q != 0 {
		q = Q
		goto M
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = w
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	Fn9870(m, b+704, b+304, b+288, b+272)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(al+-1) {
		goto O
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto h
	}
	h = g
	A = i
p:
	if h&-129 != 67 {
		goto P
	}
	s = -32
Q:
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	if be != base.I32_trunc_sat_f64_u(A) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70]))) = 0
R:
	S = s + 4
	if S != 0 {
		s = S
		goto Q
	}
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	if 1 < uint64(h+-1) {
		goto S
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto i
	}
q:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bg == 0 {
		goto T
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b9
	Fn10004(m, l0, b+208, b+192)
	a = m.M
U:
	m.G0 = b + 3136
	return
v:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	Fn9207(m, b+880, b+528)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bC
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	D = j + base.I32_trunc_sat_f64_u(cz)
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aU) < 3 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(aV) <= 2 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = *(*int64)(unsafe.Add(a, uint32(j+aW)+16))
	if f == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(f) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
k:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(Z+-1) {
		goto W
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		t = d
		goto f
	}
	goto c
w:
	if e&4398046511104 != 0 {
		L = b + 880
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
j:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Y
	goto k
V:
	if f&4398046511104 != 0 {
		N = b + 848
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto k
W:
	if Z == 0 {
		t = d
		goto f
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	aX = Fn10003(m, b+512)
	a = m.M
	if aX == 0 {
		t = d
		goto f
	}
	goto c
r:
	Fn10017(m, 42, 97192)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = l
	if l == 0 {
		goto r
	}
	if l != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto r
	}
	goto o
h:
	if ak != 67 {
		goto X
	}
	r = -32
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	if bc != base.I32_trunc_sat_f64_u(i) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70]))) = 0
Z:
	R = r + 4
	if R != 0 {
		r = R
		goto Y
	}
X:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	if g&4294967167 != 67 {
		goto aa
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b0
ab:
	am = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	Fn10143(m, b+880, 3, b+640)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ap
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b3
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	h = ap
	A = cC
	goto p
O:
	if al == 0 {
		goto h
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	bb = Fn10003(m, b+256)
	a = m.M
	if bb != 0 {
		h = g
		A = i
		goto p
	}
	goto h
aa:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	Fn9072(m, b+880, b+240)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto ab
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4686476173738246144
	goto q
S:
	if h == 0 {
		goto i
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	bf = Fn10003(m, b+224)
	a = m.M
	if bf != 0 {
		goto q
	}
	goto i
T:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto U
m:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cn
	G = az
	goto z
y:
	if ay == 0 {
		goto n
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	bm = Fn10003(m, b+64)
	a = m.M
	if bm == 0 {
		goto n
	}
	goto m
g:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn9559(m, b+880, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto B
A:
	if k != 1 {
		goto g
	}
	if G != 1 {
		goto g
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+928))
	H = 1
	I = base.F64_add(y, cE)
	goto C
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, u, c, h, am, i, r, an, v, w, x, ao, j int32
	var ap, aq, y, ar, as, at, z, k, au, l, s, av, A, B, C, aw int32
	var ax, ay, D, n, az, o, t, aA, E, F, G, aB, aC, aD, aE, aF int32
	var aG, aH, aI, H, e, aJ, I, aK, aL, aM, aN, J, f, aO, K, aP int32
	var aQ, aR, p, q, L, aS, aT, aU, N, g, aV, O, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5 int32
	var d, a6, a7, a8, a9, ba, bb, P, Q, bc, bd, R, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, S, T, bJ, bK, U int64
	var V, bL, bM, W, X, bN, bO, bP, bQ, bR, bS, bT, bU, Y, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, Z, b8, b9, aa, ca int64
	var cb, cc, cd, ce, ab, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var ac, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, ad, ae, cH, cI, af, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, ag int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc float64
	var dd, de, df, ah, ai float64
	aj = m.G0
	b = aj - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ak-(b+1024)) < 131073 {
		goto d
	}
	Fn8678(m, b+1024)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a7
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto h
	}
	h = u
i:
	if h == 0 {
		i = u
		goto j
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = am
j:
	if i == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[72])))
	if int32(uint32(r)>>16) != i {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	v = c + an
	w = r & 65535
	x = w << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a9
	cY = *(*float64)(unsafe.Add(a, uint32(v+x+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cY
k:
	P = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bd
	Fn9120(m, b+944, 2)
	a = m.M
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = c + base.I32_trunc_sat_f64_u(cZ)
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4676843077489393664
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aq)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if y != 0 {
		goto l
	}
	ar = Fn10115(m, 894272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(ar)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	Fn9394(m, b+832, b+704, 2611896, b+688)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	Fn9876(m, b+832, b+672, b+656, b+640, b+624)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto n
	}
	k = z
o:
	if k == 0 {
		l = z
		goto p
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = au
p:
	if l == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[73])))
	if int32(uint32(s)>>16) != l {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	A = c + av
	B = s & 65535
	C = B << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bq
	c1 = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c1
q:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	Fn10157(m, b+992, b+592, 183536, 6106560)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	Fn9900(m, b+928, b+576, b+560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto r
	}
	n = D
s:
	if n == 0 {
		o = D
		goto t
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = az
t:
	if o == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[74])))
	if int32(uint32(t)>>16) != o {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	E = c + aA
	F = t & 65535
	G = F << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	c3 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c3
u:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	Fn10157(m, b+832, b+528, 183536, 6106704)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = T
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	Fn9900(m, b+912, b+512, b+496)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if U == 0 {
		goto b
	}
	if U != 7 {
		goto v
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(c4) == 0 {
		goto b
	}
v:
	V = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if V == 0 {
		goto b
	}
	if V != 7 {
		goto w
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto b
	}
w:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn10157(m, b+1008, b+480, 894152, 6106776)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if aF != 72 {
		goto x
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c6))+12))
	if aG == 0 {
		goto y
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = W
	Fn10157(m, b+832, b+352, 111680, 6106848)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bS
	Fn10157(m, b+880, b+336, 183536, 6106920)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	H = 3
	Fn9120(m, b+864, H)
	a = m.M
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	e = c + base.I32_trunc_sat_f64_u(c8)
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = c9
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bU)
	aJ = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4692395119708471296
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if I != 0 {
		goto z
	}
	aK = Fn10115(m, 894296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aK)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	Fn9394(m, b+832, b+320, 2611968, b+304)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
A:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	Fn9870(m, b+976, b+288, b+272, b+256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
B:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cj
C:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	Fn10157(m, b+832, b+144, 894120, 6107136)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cG
	Fn10157(m, b+832, b+128, 183536, 6107208)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ae
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9886(m, b+736, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(af+-1) {
		goto D
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto c
	}
b:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 3072
	return
a:
	return
h:
	h = base.I32_trunc_sat_f64_u(cX)
	goto i
e:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bb
	Fn9162(m, b+832, b+720, 465008, 6106416)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(y)
	goto m
n:
	k = base.I32_trunc_sat_f64_u(c0)
	goto o
f:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	Fn9162(m, b+832, b+608, 427392, 6106488)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto q
r:
	n = base.I32_trunc_sat_f64_u(c2)
	goto s
g:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	Fn9162(m, b+832, b+544, 427392, 6106632)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto u
x:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	Fn10157(m, b+864, b+464, 111680, 6323352)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	Fn10157(m, b+832, b+448, 183536, 6323424)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	N = 3
	Fn9120(m, b+848, N)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(b)+848))
	g = c + base.I32_trunc_sat_f64_u(df)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(cm)
	aV = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dd
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = de
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4692395119708471296
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if O != 0 {
		goto E
	}
	aW = Fn10115(m, 910888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aW)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	cq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	Fn9394(m, b+832, b+432, 6107064, b+416)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
F:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	Fn9870(m, b+832, b+400, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cA
	goto C
y:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b7
	Fn10157(m, b+832, b+240, 183536, 6106992)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b8
	da = *(*float64)(unsafe.Add(a, uint32(b)+944))
	J = 3
	Fn9120(m, b+896, J)
	a = m.M
	db = *(*float64)(unsafe.Add(a, uint32(b)+896))
	f = c + base.I32_trunc_sat_f64_u(db)
	dc = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = dc
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(b9)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aO)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = da
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4692395119708471296
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if K != 0 {
		goto G
	}
	aP = Fn10115(m, 894336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(aP)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	Fn9394(m, b+832, b+224, 2612040, b+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
H:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	p = Fn10049(m, aR, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	Fn10109(m, p, L, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(p)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	Fn9301(m, b+976, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto B
z:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(I)
	goto A
G:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(K)
	goto H
E:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(O)
	goto F
c:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn10157(m, b+832, b+64, 894120, 6107280)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	Fn10157(m, b+960, b+48, 183536, 6107352)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn9901(m, b+832, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
D:
	if af == 0 {
		goto c
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	a2 = Fn10003(m, b+80)
	a = m.M
	if a2 != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, P, aK, Q, q, r, aL, s, aM, aN, R, aO, aP, aQ, S int32
	var T, t, u, v, l, w, x, y, U, z, e, V, W, aR, aS, X int32
	var aT, Y, aU, aV, aW, Z, A, aX, aY, B, aZ, aa, a0, ab, ac, C int32
	var i, a1, a2, ad, ae, af, ag, ah, ai, aj, ak, a3, al, am, an, ao int32
	var D, E, F, G, a4, H, I, a5, ap, aq, J, ar, as, at, a6, au int32
	var d, av, aw, a7, ax, ay, az, aA, aB int32
	var a8, a9, p, ba, bb, aC, bc, bd, aD, be, bf, bg, aE, bh, bi, j int64
	var aF, aG, bj, K, L, k, aH, aI, bk int64
	var h, c, bl, n, f, N, O, o, g float64
	_, _, _ = aO, aV, a4
	aJ = m.G0
	b = aJ - 192
	m.G0 = b
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a9
	P = Fn9577(m, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = 195
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = base.B2i32(base.I32_wrap_i64(p) == Q) & base.B2i32(base.I32_wrap_i64(ba) == Q)
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = base.I32_trunc_sat_f64_u(h)
	aL = *(*int32)(unsafe.Add(a, _consts[78]))
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(c)
	if aL != s {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, _consts[79]))
	if aM != r {
		goto b
	}
	aN = 0
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	if R == aN {
		goto b
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[81]))
	bb = *(*int64)(unsafe.Add(a, _consts[82]))
	bl = *(*float64)(unsafe.Add(a, _consts[83]))
	D = R
	E = aP
	K = bb
	N = bl
q:
	if q == 0 {
		H = D
		I = E
		k = K
		o = N
		goto f
	}
	F = D
	G = E
	L = K
	O = N
r:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = r
	*(*int32)(unsafe.Add(a, _consts[78])) = s
	*(*int32)(unsafe.Add(a, _consts[80])) = F
	*(*int64)(unsafe.Add(a, _consts[82])) = L
	*(*float64)(unsafe.Add(a, _consts[83])) = O
	*(*int32)(unsafe.Add(a, _consts[81])) = G
	H = F
	I = G
	k = L
	o = O
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	ap = Fn10049(m, a5, 0)
	a = m.M
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto s
	}
	J = aq
t:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	at = base.I32_trunc_sat_f64_s(c)
u:
	a6 = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	d = au + J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	bk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	av = Fn10151(m, b+16, b)
	a = m.M
	if av != 2 {
		ax = av
		goto h
	}
	if base.I32_wrap_i64(k) == 2 {
		goto c
	}
	if k&4294967167 != 67 {
		goto c
	}
	aw = base.I32_trunc_sat_f64_u(o)
	if aw != 0 {
		goto v
	}
	g = float64(0)
i:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aA = base.I32_trunc_sat_f64_s(g)
w:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	m.G0 = b + 192
	return
e:
	return
b:
	if q == 0 {
		goto a
	}
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[85]))
	if S == aQ {
		goto a
	}
	T = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	v = T
	w = S
	y = T
	u = v
	l = w
	x = y
x:
	U = u + 1
	if U < u {
		goto y
	}
	z = U
z:
	if z != 512 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t+l))) = 0
A:
	e = t + l
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W != s {
		goto B
	}
	if V == r {
		goto C
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(W)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	bc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bd
	aR = Fn10130(m, b+128, b+112)
	a = m.M
	if aR == 0 {
		goto k
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(V)
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	aS = Fn10130(m, b+96, b+80)
	a = m.M
	if aS == 0 {
		goto k
	}
C:
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(t+x))) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	*(*int32)(unsafe.Add(a, _consts[85])) = l
D:
	if Y == 0 {
		goto a
	}
	if X != 0 {
		goto E
	}
	aE = 1
F:
	D = Y
	E = aT
	K = aE
	N = base.F64_convert_i32_s(X)
	goto q
a:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	A = Fn8832(m, b+64, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	aY = 0
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	j = *(*int64)(unsafe.Add(a, _consts[87]))
	n = *(*float64)(unsafe.Add(a, _consts[88]))
	if q == aY {
		H = A
		I = B
		k = j
		o = n
		goto f
	}
	aZ = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	ab = Fn10049(m, a0, aZ)
	a = m.M
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto G
	}
	C = ac
H:
	i = aa + C
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if base.F64_gt(c, float64(-2.147483649e+09)) == a1 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	af = base.I32_trunc_sat_f64_s(c)
I:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ai = base.I32_trunc_sat_f64_s(h)
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aF
	bj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	aj = Fn10151(m, b+48, b+32)
	a = m.M
	if aj != 2 {
		al = aj
		goto n
	}
	if base.I32_wrap_i64(j) == 2 {
		goto d
	}
	if j&4294967167 != 67 {
		goto d
	}
	ak = base.I32_trunc_sat_f64_u(n)
	if ak != 0 {
		goto K
	}
	f = float64(0)
o:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto p
	}
	ao = base.I32_trunc_sat_f64_s(f)
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(B)
	*(*int32)(unsafe.Add(a, _consts[85])) = C
	F = A
	G = B
	L = j
	O = n
	goto r
y:
	z = 2147483647
	goto z
k:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != 0 {
		v = z
		w = Z
		y = l
		u = v
		l = w
		x = y
		goto x
	}
	goto a
E:
	aE = 72
	goto F
G:
	C = ab
	goto H
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	ad = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	ae = ad
P:
	af = ae
	goto I
M:
	ad = -2147483648
	goto N
O:
	ae = 0
	goto P
m:
	if base.F64_lt(h, float64(0)) != 0 {
		goto Q
	}
	ag = 2147483647
R:
	if base.F64_ne(h, h) != 0 {
		goto S
	}
	ah = ag
T:
	ai = ah
	goto J
Q:
	ag = -2147483648
	goto R
S:
	ah = 0
	goto T
d:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	goto o
n:
	if al != 0 {
		f = float64(0)
		goto o
	}
	goto d
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+ak)))
	al = base.B2i32(a3 == 0)
	goto n
p:
	if base.F64_lt(f, float64(0)) != 0 {
		goto U
	}
	am = 2147483647
V:
	if base.F64_ne(f, f) != 0 {
		goto W
	}
	an = am
X:
	ao = an
	goto L
U:
	am = -2147483648
	goto V
W:
	an = 0
	goto X
s:
	J = ap
	goto t
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto Y
	}
	ar = 2147483647
Z:
	if base.F64_ne(c, c) != 0 {
		goto aa
	}
	as = ar
ab:
	at = as
	goto u
Y:
	ar = -2147483648
	goto Z
aa:
	as = 0
	goto ab
c:
	g = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(o))
	goto i
h:
	if ax != 0 {
		g = float64(0)
		goto i
	}
	goto c
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(au+aw)))
	ax = base.B2i32(a7 == 0)
	goto h
j:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ac
	}
	ay = 2147483647
ad:
	if base.F64_ne(g, g) != 0 {
		goto ae
	}
	az = ay
af:
	aA = az
	goto w
ac:
	ay = -2147483648
	goto ad
ae:
	az = 0
	goto af
}
