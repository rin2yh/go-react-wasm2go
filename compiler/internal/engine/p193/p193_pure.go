package p193

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p192"
	"unsafe"
)

func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aJ, a, aK, aL, aM, aN, aO, A, aP, aQ, aR, B, aS, aT, aU, C int32
	var aV, aW, aX, aY, aZ, D, a0, a1, E, a2, a3, F, a4, a5, G, a6 int32
	var a7, H, a8, a9, I, ba, bb, J, bc, bd, K, be, bf, L, bg, bh int32
	var N, O, o, e, bi, bj, bk, bl, d, P, bm, f, g, bn int32
	var c, Q, bo, bp, R, S, bq, br, T, bs, bt, bu, bv, U, V, bw int64
	var bx, p, by, W, X, bz, bA, bB, bC, bD, bE, bF, bG, Y, Z, bH int64
	var bI, q, bJ, aa, ab, bK, bL, bM, bN, bO, bP, bQ, bR, h, ac, bS int64
	var bT, bU, bV, bW, i, ad, bX, bY, bZ, b0, b1, j, ae, b2, b3, b4 int64
	var b5, b6, k, r, af, ag, b7, b8, b9, ca, cb, cc, cd, ce, l, s int64
	var ah, ai, cf, cg, ch, ci, n, t, aj, ak, cj, ck, cl, cm, al, am int64
	var cn, co, cp, cq, cr, cs, ct, cu, an, ao, cv, cw, cx, cy, ap, aq int64
	var cz, cA, cB, cC, ar, as, cD, cE, cF, cG, cH, cI, cJ, cK, at, au int64
	var cL, cM, cN, cO, av, aw, cP, cQ, cR, cS, ax, u, ay, az, v, aA int64
	var aB, w, aC, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, x, y, z, c2, c3, c4, aD, c5, c6, c7, aE, c8, c9 float64
	var da, aF, db, dc, dd, aG, de, df, dg, aH, dh, di, dj, aI float64
	aJ = m.G0
	a = aJ - 3232
	m.G0 = a
	if 33030144 <= uint32(a+1184) {
		goto b
	}
	aK = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aK-(a+1184)) < 131073 {
		goto b
	}
	Fn8678(m, a+1184)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	Fn9878(m, a+1152, a+784, a+768)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	if base.I32_wrap_i64(R) != 4 {
		goto c
	}
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = br
	T = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = S
	Fn9070(m, a+1136, 3, a+736, a+720)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bv
	U = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = U
	V = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = V
	bw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = V
	Fn9878(m, a+1056, a+704, a+688)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = p
	by = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = by
	if base.I32_wrap_i64(p) != 4 {
		goto e
	}
	W = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = W
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = X
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = X
	Fn9070(m, a+1056, 3, a+656, a+640)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bC
f:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bG
	Y = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = Z
	bH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Z
	Fn9878(m, a+1056, a+624, a+608)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = q
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bJ
	if base.I32_wrap_i64(q) != 4 {
		goto g
	}
	aa = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aa
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ab
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ab
	Fn9070(m, a+1056, 3, a+576, a+560)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bN
h:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bR
	x = *(*float64)(unsafe.Add(b, uint32(a)+1168))
	if base.F64_gt(x, float64(0.04045)) == 0 {
		goto i
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_div(base.F64_add(x, float64(0.055)), float64(1.055))
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = h
	ac = 4612586738352862003
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bS
	Fn9473(m, a+1056, a+544, a+528)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bU
j:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bW
	y = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	if base.F64_gt(y, float64(0.04045)) == 0 {
		goto k
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_div(base.F64_add(y, float64(0.055)), float64(1.055))
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = i
	ad = 4612586738352862003
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = i
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bX
	Fn9473(m, a+1056, a+512, a+496)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bZ
l:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b1
	z = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.F64_gt(z, float64(0.04045)) == 0 {
		goto m
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_div(base.F64_add(z, float64(0.055)), float64(1.055))
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j
	ae = 4612586738352862003
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = b2
	Fn9473(m, a+1056, a+480, a+464)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = b4
n:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b6
	k = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	r = k & 4294967295
	if r != 4 {
		goto o
	}
	af = 4601100757863216290
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = af
	ag = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ag
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ag
	Fn9070(m, a+1056, 2, a+432, a+416)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ca
p:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ce
	l = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	s = l & 4294967295
	if s != 4 {
		goto q
	}
	ah = 4600113568824896677
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ah
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ai
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ai
	Fn9070(m, a+1056, 2, a+384, a+368)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aD = c3
r:
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	n = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	t = n & 4294967295
	if t != 4 {
		goto s
	}
	aj = 4595671218152458420
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aj
	ak = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ak
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ak
	Fn9070(m, a+1056, 2, a+336, a+320)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aE = c6
t:
	if r != 4 {
		goto u
	}
	al = 4596827742536767164
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = al
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = am
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = am
	Fn9070(m, a+1056, 2, a+288, a+272)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cq
v:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cu
	if s != 4 {
		goto w
	}
	an = 4604617168452267173
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = an
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ao
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ao
	Fn9070(m, a+1056, 2, a+240, a+224)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aF = c9
x:
	db = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if t != 4 {
		goto y
	}
	ap = 4589866978952703325
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ap
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aq
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aq
	Fn9070(m, a+1056, 2, a+192, a+176)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aG = dc
z:
	if r != 4 {
		goto A
	}
	ar = 4581220067668151973
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ar
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = as
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = as
	Fn9070(m, a+1056, 2, a+144, a+128)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cG
B:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cK
	if s != 4 {
		goto C
	}
	at = 4593253685872485938
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = at
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = au
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = au
	Fn9070(m, a+1056, 2, a+96, a+80)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aH = df
D:
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1136))
	if t != 4 {
		goto E
	}
	av = 4606736562436907729
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = av
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aw
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aw
	Fn9070(m, a+1056, 2, a+48, a+32)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	aI = di
F:
	bg = *(*int32)(unsafe.Add(b, _consts[1]))
	bh = 3
	N = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	O = int32(*(*uint16)(unsafe.Add(b, uint32(N<<1)+uint32(_consts[3]))))
	o = N * 12
	e = *(*int32)(unsafe.Add(b, uint32(o)+uint32(_consts[4])))
	bi = *(*int32)(unsafe.Add(b, uint32(o)+uint32(_consts[5])))
	if uint32(bi) <= uint32(e) {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(o)+uint32(_consts[4]))) = e + O
	bj = *(*int32)(unsafe.Add(b, _consts[6]))
	bk = 72
	*(*uint8)(unsafe.Add(b, uint32(bj+int32(uint32(e)>>4)))) = uint8(bk)
	d = e
H:
	P = 0
	bm = *(*int32)(unsafe.Add(b, _consts[1]))
	f = bm + d
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = bh
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(f))) = P
	g = bg + d
	ax = base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_add(aF, db), aG), float64(100)))
	if 18444492273895866367 < uint64(ax) {
		goto I
	}
	u = ax
J:
	if u == 0 {
		goto K
	}
	ay = u
L:
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = ay
	az = base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_add(aD, c5), aE), float64(100)))
	if 18444492273895866367 < uint64(az) {
		goto M
	}
	v = az
N:
	if v == 0 {
		goto O
	}
	aA = v
P:
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = aA
	aB = base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_add(aH, dh), aI), float64(100)))
	if 18444492273895866367 < uint64(aB) {
		goto Q
	}
	w = aB
R:
	if w == 0 {
		goto S
	}
	aC = w
T:
	*(*int64)(unsafe.Add(b, uint32(g)+32)) = aC
	*(*int32)(unsafe.Add(b, uint32(g))) = 3
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_convert_i32_u(d)
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 72
	bn = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bn == 0 {
		goto U
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cW
	Fn10004(m, l0, a+16, a)
	b = m.M
V:
	m.G0 = a + 3232
	return
a:
	return
c:
	if R == 1 {
		A = a + 1152
		goto W
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bt
	Fn9067(m, a+1056, a+752)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = a + 1056
W:
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	cZ = *(*float64)(unsafe.Add(b, uint32(A)))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_div(cZ, float64(255))
	goto d
e:
	if p == 1 {
		B = a + 1152
		goto X
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bE
	Fn9067(m, a+1056, a+672)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	B = a + 1056
X:
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	c0 = *(*float64)(unsafe.Add(b, uint32(B)))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_div(c0, float64(255))
	goto f
g:
	if q == 1 {
		C = a + 1152
		goto Y
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bP
	Fn9067(m, a+1056, a+592)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = a + 1056
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 1
	c1 = *(*float64)(unsafe.Add(b, uint32(C)))
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_div(c1, float64(255))
	goto h
i:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_div(x, float64(12.92))
	goto j
k:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_div(y, float64(12.92))
	goto l
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_div(z, float64(12.92))
	goto n
o:
	if k == 1 {
		D = a + 1168
		goto Z
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cc
	Fn9067(m, a+1056, a+448)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = a + 1056
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	c2 = *(*float64)(unsafe.Add(b, uint32(D)))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_mul(c2, float64(0.4124))
	goto p
q:
	if l == 1 {
		E = a + 1120
		goto aa
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ci
	Fn9067(m, a+1056, a+400)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	E = a + 1056
aa:
	c4 = *(*float64)(unsafe.Add(b, uint32(E)))
	aD = base.F64_mul(c4, float64(0.3576))
	goto r
s:
	if n == 1 {
		F = a + 1104
		goto ab
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cm
	Fn9067(m, a+1056, a+352)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = a + 1056
ab:
	c7 = *(*float64)(unsafe.Add(b, uint32(F)))
	aE = base.F64_mul(c7, float64(0.1805))
	goto t
u:
	if k == 1 {
		G = a + 1168
		goto ac
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cs
	Fn9067(m, a+1056, a+304)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	G = a + 1056
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	c8 = *(*float64)(unsafe.Add(b, uint32(G)))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_mul(c8, float64(0.2126))
	goto v
w:
	if l == 1 {
		H = a + 1120
		goto ad
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cy
	Fn9067(m, a+1056, a+256)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	H = a + 1056
ad:
	da = *(*float64)(unsafe.Add(b, uint32(H)))
	aF = base.F64_mul(da, float64(0.7152))
	goto x
y:
	if n == 1 {
		I = a + 1104
		goto ae
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cC
	Fn9067(m, a+1056, a+208)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	I = a + 1056
ae:
	dd = *(*float64)(unsafe.Add(b, uint32(I)))
	aG = base.F64_mul(dd, float64(0.0722))
	goto z
A:
	if k == 1 {
		J = a + 1168
		goto af
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cI
	Fn9067(m, a+1056, a+160)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	J = a + 1056
af:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = 1
	de = *(*float64)(unsafe.Add(b, uint32(J)))
	*(*float64)(unsafe.Add(b, uint32(a)+1152)) = base.F64_mul(de, float64(0.0193))
	goto B
C:
	if l == 1 {
		K = a + 1120
		goto ag
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cO
	Fn9067(m, a+1056, a+112)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	K = a + 1056
ag:
	dg = *(*float64)(unsafe.Add(b, uint32(K)))
	aH = base.F64_mul(dg, float64(0.1192))
	goto D
E:
	if n == 1 {
		L = a + 1104
		goto ah
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cS
	Fn9067(m, a+1056, a+64)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	L = a + 1056
ah:
	dj = *(*float64)(unsafe.Add(b, uint32(L)))
	aI = base.F64_mul(dj, float64(0.9505))
	goto F
G:
	bl = Fn10019(m, O, 72)
	b = m.M
	d = bl
	goto H
I:
	u = 9221120237041090560
	goto J
K:
	ay = -2243003720663040
	goto L
M:
	v = 9221120237041090560
	goto N
O:
	aA = -2243003720663040
	goto P
Q:
	w = 9221120237041090560
	goto R
S:
	aC = -2243003720663040
	goto T
U:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cY
	goto V
}
func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, b, a7, a8, a9, S, c, g, ba, h, E, bb, T, U, V, bc int32
	var bd, be, W, i, bf, j, F, bg, X, Y, Z, bh, bi, bj, aa, k int32
	var bk, l, G, bl, ab, ac, ad, bm, bn, bo, bp, bq, br, bs, bt, ae int32
	var n, bu, o, H, bv, af, ag, ah, bw, bx, by, bz, bA, bB, ai, p int32
	var bC, q, I, bD, aj, ak, al, bE, bF, am, r, bG, s, J, bH, an int32
	var ao, ap, bI, aq, t, bJ, u, K, bK, ar, as, at, bL, bM, bN, au int32
	var v, bO, w, L, bP, av, aw, ax, bQ, bR, ay, x, bS, y, N, bT int32
	var az, aA, aB, bU, bV, bW int32
	var d, bX, bY, z, bZ, b0, b1, b2, b3, b4, aC, aD, b5, b6, b7, b8 int64
	var b9, ca, aE, aF, cb, cc, cd, ce, cf, cg, aG, aH, aI, ch, ci, cj int64
	var ck, aJ, aK, e, cl, cm, cn, co, cp, aL, aM, aN, aO, f, aP, aQ int64
	var cq, cr, cs, ct, aR, cu, cv, cw, cx, cy, cz, O, P, cA, cB, cC int64
	var cD, cE, cF, cG, cH, aS, cI, cJ, cK, cL, cM, cN, aT, aU, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, aV, aW, cW, cX, cY, cZ, c0, c1, aX, aY int64
	var c2, c3, c4, c5, A, B, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, aZ, a0, di, dj, dk, dl, dm, dn, do, dp, a1, a2, dq, dr int64
	var ds, dt, du, dv, a3 int64
	var dw, dx, dy, dz, Q, R, dA, dB, dC, C, D, dD, dE, dF, a4, a5 float64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP float64
	a6 = m.G0
	b = a6 - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+1136)) < 131073 {
		goto d
	}
	Fn8678(m, b+1136)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	Fn10157(m, b+1104, b+736, 130624, 3980184)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b0
	S = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*float64)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b1 == 7 {
		goto o
	}
	g = S
p:
	if g == 0 {
		h = S
		goto q
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ba
q:
	if h == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[7])))
	if int32(uint32(E)>>16) != h {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	T = c + bb
	U = E & 65535
	V = U << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b2
	dx = *(*float64)(unsafe.Add(a, uint32(T+V+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dx
r:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	Fn10157(m, b+1056, b+704, 449312, 3980328)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b6
	be = Fn10129(m, b+688, 265392, 3)
	a = m.M
	if be == 0 {
		goto s
	}
	C = float64(246504)
	D = float64(246424)
b:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = C
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cv
	ae = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw == 7 {
		goto t
	}
	n = ae
u:
	if n == 0 {
		o = ae
		goto v
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bu
v:
	if o == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(H)>>16) != o {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + bv
	ag = H & 65535
	ah = ag << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cx
	dE = *(*float64)(unsafe.Add(a, uint32(af+ah+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dE
w:
	O = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = O
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cD
	Fn9870(m, b+928, b+400, b+384, b+368)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if by != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bz = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dF))))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bz)
y:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aS+-1) {
		goto z
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto g
	}
c:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dl
	ay = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto A
	}
	x = ay
B:
	if x == 0 {
		y = ay
		goto C
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bS
C:
	if y == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[9])))
	if int32(uint32(N)>>16) != y {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	az = c + bT
	aA = N & 65535
	aB = aA << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dn
	dP = *(*float64)(unsafe.Add(a, uint32(az+aB+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dP
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dq
	Fn9870(m, b+928, b+32, b+16, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW == 0 {
		goto E
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
F:
	m.G0 = b + 3184
	return
a:
	return
o:
	g = base.I32_trunc_sat_f64_u(dw)
	goto p
e:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b4
	Fn9162(m, b+928, b+720, 444352, 3980256)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto r
s:
	W = 0
	dy = *(*float64)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b7 == 7 {
		goto G
	}
	i = W
H:
	if i == 0 {
		j = W
		goto I
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bf
I:
	if j == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[10])))
	if int32(uint32(F)>>16) != j {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	X = c + bg
	Y = F & 65535
	Z = Y << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b8
	dz = *(*float64)(unsafe.Add(a, uint32(X+Z+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dz
J:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	Fn10157(m, b+1024, b+656, 449312, 3980472)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cc
	Q = float64(125264)
	R = float64(246464)
	bj = Fn10129(m, b+640, 250056, 4)
	a = m.M
	if bj != 0 {
		C = Q
		D = R
		goto b
	}
	aa = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto K
	}
	k = aa
L:
	if k == 0 {
		l = aa
		goto M
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bk
M:
	if l == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[11])))
	if int32(uint32(G)>>16) != l {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ab = c + bl
	ac = G & 65535
	ad = ac << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	dB = *(*float64)(unsafe.Add(a, uint32(ab+ad+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dB
N:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	Fn10157(m, b+992, b+608, 449312, 3980616)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if aI == 0 {
		C = Q
		D = R
		goto b
	}
	if aI != 7 {
		goto O
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		C = Q
		D = R
		goto b
	}
O:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ci
	Fn10155(m, b+1008, b+592, 444352, 3980688, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	Fn10157(m, b+928, b+576, 449312, 3980760)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aK
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	Fn8818(m, b+976, b+560, b+544, b+528)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cl&4294967167 != 67 {
		goto P
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cn
Q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4691463283603931136
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4691464657993465856
	Fn10143(m, b+944, 3, b+848)
	a = m.M
	aO = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	aQ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	cq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
	Fn9118(m, b+832, b+496, b+480, b+464, b+448)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	Fn10015(m, b+432)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	i = base.I32_trunc_sat_f64_u(dy)
	goto H
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ca
	Fn9162(m, b+928, b+672, 444352, 3980400)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto J
K:
	k = base.I32_trunc_sat_f64_u(dA)
	goto L
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cg
	Fn9162(m, b+928, b+624, 444352, 3980544)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto N
P:
	co = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cp
	Fn9072(m, b+928, b+512)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto Q
t:
	n = base.I32_trunc_sat_f64_u(dD)
	goto u
f:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	Fn9162(m, b+928, b+416, 241168, 3980832)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto w
x:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cF
	Fn9872(m, b+928, b+352)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cH
	goto y
g:
	ai = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cK == 7 {
		goto R
	}
	p = ai
S:
	if p == 0 {
		q = ai
		goto T
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bC
T:
	if q == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(I)>>16) != q {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aj = c + bD
	ak = I & 65535
	al = ak << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cL
	dH = *(*float64)(unsafe.Add(a, uint32(aj+al+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dH
U:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cP
	Fn9881(m, b+928, b+304, b+288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cR
	am = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto V
	}
	r = am
W:
	if r == 0 {
		s = am
		goto X
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bG
X:
	if s == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[13])))
	if int32(uint32(J)>>16) != s {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	an = c + bH
	ao = J & 65535
	ap = ao << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cT
	dJ = *(*float64)(unsafe.Add(a, uint32(an+ap+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dJ
Y:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cX
	aq = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto Z
	}
	t = aq
aa:
	if t == 0 {
		u = aq
		goto ab
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bJ
ab:
	if u == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[14])))
	if int32(uint32(K)>>16) != u {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ar = c + bK
	as = K & 65535
	at = as << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cZ
	dL = *(*float64)(unsafe.Add(a, uint32(ar+at+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dL
ac:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	Fn9870(m, b+944, b+240, b+224, b+208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	A = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	B = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	dc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	Fn9924(m, b+928, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	au = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if de == 7 {
		goto ad
	}
	v = au
ae:
	if v == 0 {
		w = au
		goto af
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bO
af:
	if w == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[15])))
	if int32(uint32(L)>>16) != w {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	av = c + bP
	aw = L & 65535
	ax = aw << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = df
	dN = *(*float64)(unsafe.Add(a, uint32(av+ax+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dN
ag:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	Fn9881(m, b+928, b+80, b+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
z:
	if aS == 0 {
		goto c
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	bB = Fn10003(m, b+336)
	a = m.M
	if bB == 0 {
		goto c
	}
	goto g
R:
	p = base.I32_trunc_sat_f64_u(dG)
	goto S
k:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cN
	Fn9162(m, b+928, b+320, 444040, 3980904)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto U
V:
	r = base.I32_trunc_sat_f64_u(dI)
	goto W
l:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	Fn9162(m, b+928, b+272, 444120, 3980976)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto Y
Z:
	t = base.I32_trunc_sat_f64_u(dK)
	goto aa
m:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	Fn9162(m, b+928, b+256, 444136, 3981048)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ac
ad:
	v = base.I32_trunc_sat_f64_u(dM)
	goto ae
n:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	Fn9162(m, b+928, b+96, 444040, 3981120)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ag
A:
	x = base.I32_trunc_sat_f64_u(dO)
	goto B
h:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	Fn9162(m, b+928, b+48, 241168, 3981192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto D
E:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto F
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, aR, z, aS, aT, aU, aV, A, B int32
	var aW, C, D, aX, f, e, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, E, c, bt, F, bu, bv int32
	var d, G, bw, bx, by, bz, bA, bB, H, bC, bD, I, bE, bF, bG, bH int64
	var J, bI, bJ, K, g, bK, bL, bM, bN, bO, L, h, bP, bQ, bR, N int64
	var i, bS, bT, bU, bV, bW, O, j, bX, bY, bZ, b0, P, b1, b2, b3 int64
	var b4, l, b5, b6, Q, b7, b8, b9, ca, cb, cc, cd, R, ce, cf, cg int64
	var ch, ci, cj, n, S, ck, cl, cm, cn, T, co, cp, cq, U, cr, cs int64
	var o, V, ct, cu, cv, cw, W, cx, cy, cz, X, cA, Y, Z, cB, cC int64
	var cD, cE, cF, cG, aa, ab, cH, cI, ac, ad, ae, k, cJ, cK, cL, cM int64
	var af, cN, cO, cP, cQ, p, cR, cS, ag, cT, cU, cV, cW, q, cX, cY int64
	var ah, cZ, c0, c1 int64
	var ai, aj, c2, c3, c4, ak, al, am, an, c5, c6, c7, ao, c8, c9, da float64
	var db, ap, aq, r, s, ar, as, at, dc, dd, de, df, t, au, av, aw float64
	var dg, dh, di, u, ax, ay, dj, dk, az, aA, aB, dl, aC, dm, dn, aD float64
	var do, dp, aE, aF, v, aG, aH, aI, aJ, w, x, y, dq float64
	aK = m.G0
	b = aK - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aL-(b+1040)) < 131073 {
		goto k
	}
	Fn8678(m, b+1040)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(G+-1) {
		goto w
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto l
	}
f:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aR + l1
	H = int64(*(*uint8)(unsafe.Add(a, uint32(z)+208)))
	c3 = *(*float64)(unsafe.Add(a, uint32(z)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bC
	Fn10157(m, b+3088, b+720, 590248, 4533648)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
x:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(I+-1) {
		goto y
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto m
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C + l1
	c6 = *(*float64)(unsafe.Add(a, uint32(D)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c6
	L = int64(*(*uint8)(unsafe.Add(a, uint32(D)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = h
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	Fn9881(m, b+3088, b+608, b+592)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bR
	f = C
z:
	e = f + l1
	c7 = *(*float64)(unsafe.Add(a, uint32(e)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	ao = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ao
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	Fn9870(m, b+3088, b+576, b+560, b+544)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	da = *(*float64)(unsafe.Add(a, uint32(e)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = da
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j
	bX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	Fn9870(m, b+3088, b+528, b+512, b+496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	db = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(P+-1) {
		goto A
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto n
	}
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Q+-1) {
		goto B
	}
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto o
	}
g:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	de = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	Fn10157(m, b+928, b+384, 444304, 4534080)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
C:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	Fn634(m, b+3088, b+368)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	df = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	n = cj
	t = df
D:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(S+-1) {
		goto E
	}
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto p
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ao
	U = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	dh = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	cr = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	Fn10157(m, b+3088, b+304, 585704, 4534296)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	di = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	u = di
	o = cs
F:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(V+-1) {
		goto G
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto q
	}
i:
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	dk = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	cA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cA
	Fn10157(m, b+3088, b+240, 56584, 4534512)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
H:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	az = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = az
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(Z+-1) {
		goto I
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto r
	}
j:
	dm = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dm
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	cH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	Fn10157(m, b+880, b+176, 262352, 4534728)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cI
	ac = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	dn = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ad = ac
	aD = dn
J:
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+336)))
	do = *(*float64)(unsafe.Add(a, uint32(e)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	Fn9870(m, b+3088, b+160, b+144, b+128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(af+-1) {
		goto K
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto s
	}
d:
	aH = float64(97272)
L:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ag+-1) {
		goto M
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto t
	}
e:
	y = float64(97272)
u:
	E = 11
	Fn9120(m, l0, E)
	a = m.M
	dq = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(dq)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = c8
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = c4
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = c9
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bT)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = db
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(b0)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = az
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aD
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = dp
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = aH
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(cM)
	bt = 50115
	*(*uint16)(unsafe.Add(a, uint32(c)+89)) = uint16(bt)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = y
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if F != 0 {
		goto N
	}
	bu = Fn10115(m, 590576)
	a = m.M
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bu)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9394(m, b+3088, b+16, 2345928, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
O:
	m.G0 = b + 3104
	return
a:
	return
l:
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	Fn10157(m, b+3088, b+752, 590248, 4533504)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if aP != 0 {
		goto P
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(c2) == 0 {
		goto f
	}
P:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	Fn10157(m, b+3088, b+736, 590248, 4533576)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto x
w:
	if G == 0 {
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bx
	aN = Fn10003(m, b+768)
	a = m.M
	if aN == 0 {
		goto f
	}
	goto l
m:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bH
	Fn10157(m, b+1024, b+688, 316456, 4533720)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(J+-1) {
		goto Q
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
R:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + l1
	c5 = *(*float64)(unsafe.Add(a, uint32(B)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c5
	K = int64(*(*uint8)(unsafe.Add(a, uint32(B)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bM
	Fn9870(m, b+3088, b+656, b+640, b+624)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bO
	f = A
	goto z
y:
	if I == 0 {
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bF
	aT = Fn10003(m, b+704)
	a = m.M
	if aT == 0 {
		goto b
	}
	goto m
Q:
	if J == 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bJ
	aV = Fn10003(m, b+672)
	a = m.M
	if aV == 0 {
		goto b
	}
	goto R
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	Fn10157(m, b+3088, b+464, 56584, 4533792)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	l = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = r
	if 1 < uint64(l+-1) {
		goto S
	}
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto c
	}
	ar = s
T:
	n = 195
	t = ar
	goto D
A:
	if P == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	a0 = Fn10003(m, b+480)
	a = m.M
	if a0 == 0 {
		goto c
	}
	goto n
S:
	if l == 0 {
		goto c
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	a2 = Fn10003(m, b+448)
	a = m.M
	if a2 == 0 {
		goto c
	}
	ar = float64(0)
	goto T
o:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	Fn10157(m, b+960, b+416, 444304, 4533936)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a5 != 0 {
		goto U
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto g
	}
U:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	Fn10157(m, b+3088, b+400, 444304, 4534008)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cd
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dd
	goto C
B:
	if Q == 0 {
		goto g
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b8
	a3 = Fn10003(m, b+432)
	a = m.M
	if a3 == 0 {
		goto g
	}
	goto o
p:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	Fn10157(m, b+3088, b+336, 585704, 4534152)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	aw = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aw
	if base.I32_wrap_i64(T) != 0 {
		goto V
	}
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto h
	}
V:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	Fn10157(m, b+944, b+320, 585704, 4534224)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	u = dg
	o = cq
	goto F
E:
	if S == 0 {
		goto h
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	a9 = Fn10003(m, b+352)
	a = m.M
	if a9 == 0 {
		goto h
	}
	goto p
q:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	Fn10157(m, b+3088, b+272, 56584, 4534368)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = W
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cx
	if base.I32_wrap_i64(W) != 0 {
		goto W
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(dj) == 0 {
		goto i
	}
W:
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	Fn10157(m, b+3088, b+256, 56584, 4534440)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto H
G:
	if V == 0 {
		goto i
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cu
	bd = Fn10003(m, b+288)
	a = m.M
	if bd == 0 {
		goto i
	}
	goto q
r:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cE
	Fn10157(m, b+912, b+208, 262352, 4534584)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bj != 0 {
		goto X
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto j
	}
X:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	Fn10157(m, b+3088, b+192, 262352, 4534656)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aa
	aC = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aC
	ad = aa
	aD = aC
	goto J
I:
	if Z == 0 {
		goto j
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cC
	bh = Fn10003(m, b+224)
	a = m.M
	if bh == 0 {
		goto j
	}
	goto r
v:
	aH = float64(46576)
	goto L
s:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	Fn10157(m, b+3088, b+96, 56584, 4534800)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	p = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = v
	if 1 < uint64(p+-1) {
		goto Y
	}
	aG = float64(0)
	if base.F64_gt(v, aG)|base.F64_lt(v, aG) != 1 {
		goto d
	}
	goto v
K:
	if af == 0 {
		goto d
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cO
	bn = Fn10003(m, b+112)
	a = m.M
	if bn == 0 {
		goto d
	}
	goto s
Y:
	if p == 0 {
		goto d
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	bp = Fn10003(m, b+80)
	a = m.M
	if bp != 0 {
		goto v
	}
	goto d
t:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	Fn10157(m, b+3088, b+48, 56584, 4534872)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	q = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = w
	if 1 < uint64(q+-1) {
		goto Z
	}
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto e
	}
	y = x
	goto u
M:
	if ag == 0 {
		goto e
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	bq = Fn10003(m, b+64)
	a = m.M
	if bq == 0 {
		goto e
	}
	goto t
Z:
	if q == 0 {
		goto e
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	bs = Fn10003(m, b+32)
	a = m.M
	if bs != 0 {
		y = float64(0)
		goto u
	}
	goto e
N:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(F)
	goto O
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, b, au, av, aw, ax, ay, az, s, t, aA, aB, aC, d, aD, e int32
	var aE, aF, aG, aH, aI, u, f, aJ, v, aK, aL, aM, w, g, aN, x int32
	var aO, aP, aQ, l, n, y, aR, aS, z, h, aT, A, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, B, i, o, C, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, j, p, D, bg, bh, bi, bj, bk, bl, bm int32
	var c, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, r, E, bI, bJ, bK, k, bL, bM, F, bN int64
	var G, H, I, J, bO, bP, bQ, bR, bS, bT, K, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, L, cb, cc, cd int64
	var ce, cf, N, cg, ch, ci, O, P, cj, ck, cl, Q, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, R, cv, cw, cx, S, cy, cz, T, cA, cB, cC int64
	var cD, cE, U, cF, cG, cH, V, W, cI, cJ, X, Y, cK, cL, cM, cN int64
	var Z, aa, cO, cP, cQ, cR, ab, cS, ac, ad, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, ae, af, c1, c2, ag, ah, ai, aj, c3, c4, ak, al, c5, c6 int64
	var c7, c8, c9, da, am, db, an, ao, dc, dd, de, df, dg, dh, ap int64
	var di, dj, q, aq, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv float64
	var ar, as, dw, dx, dy float64
	_ = aF
	at = m.G0
	b = at - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(au-(b+1216)) < 131073 {
		goto e
	}
	Fn8678(m, b+1216)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bo
	Fn10157(m, b+1200, b+896, 183536, 5139816)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bq
	Fn10157(m, b+1184, b+880, 268120, 5139888)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if ay != 7 {
		goto f
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(di) != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	d = az
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = q
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bH
	Fn971(m, b+1104, b, b+784, b+768)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if r == 0 {
		goto b
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if r != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = q
	e = d + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dk = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	Fn9887(m, b+1024, b+752, b+736)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aF = base.B2i32(k == 0)
	if k == 0 {
		goto c
	}
	if k != 7 {
		goto i
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto c
	}
i:
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	Fn10157(m, b+1024, b+720, 164720, 5140536)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = F
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bN
	if base.I32_wrap_i64(F) != 72 {
		goto j
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dm))+12))
	if aH == 0 {
		goto k
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = G
	Fn10157(m, b+1024, b+608, 111680, 5140608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = I
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	u = 3
	Fn9120(m, b+1056, u)
	a = m.M
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	f = d + base.I32_trunc_sat_f64_u(dn)
	aJ = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688349878990929920
	do = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = do
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bS)
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = dp
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bT)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	if v != 0 {
		goto l
	}
	aK = Fn10115(m, 676944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aK)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bW
	Fn9394(m, b+1024, b+592, 2432976, b+576)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
m:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b2
	Fn9870(m, b+1168, b+560, b+544, b+528)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	dv = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	Fn9886(m, b+944, b+432, b+416)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(S+-1) {
		goto n
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+944))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		goto d
	}
b:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 3264
	return
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + l1
	br = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = br
	dj = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dj
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	Fn10157(m, b+1136, b+864, 183536, 5139960)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bx
	Fn10157(m, b+1120, b+848, 268120, 5140032)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	Fn9901(m, b+1104, b+832, b+816, b+800)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = s
	goto g
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	Fn10157(m, b+1072, b+704, 111680, 6279144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = 3
	Fn9120(m, b+1040, z)
	a = m.M
	du = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	h = d + base.I32_trunc_sat_f64_u(du)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(r)
	aT = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cl)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688349878990929920
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aq
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dt
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if A != 0 {
		goto q
	}
	aU = Fn10115(m, 905912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aU)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = co
	Fn9394(m, b+1024, b+688, 5140680, b+672)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cu
	Fn9870(m, b+1024, b+656, b+640, b+624)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b6
	w = 3
	Fn9120(m, b+1024, w)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b8
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	g = d + base.I32_trunc_sat_f64_u(dq)
	aN = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688349878990929920
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dr
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(b9)
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ds
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(ca)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	if x != 0 {
		goto s
	}
	aO = Fn10115(m, 676984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(aO)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	Fn9394(m, b+1024, b+512, 2433048, b+496)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	l = Fn10049(m, aQ, 72)
	a = m.M
	n = d + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	Fn10109(m, l, y, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
	Fn9301(m, b+1168, b+464, b+448)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
l:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto m
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto t
q:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(A)
	goto r
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = q
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	dw = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = T
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	Fn9887(m, b+1024, b+384, b+368)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if k != 7 {
		goto u
	}
	dx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto b
	}
u:
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	Fn10157(m, b+1024, b+352, 677024, 5140752)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = U
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cF
	if base.I32_wrap_i64(U) != 7 {
		goto v
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		goto b
	}
v:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cH
	Fn10157(m, b+1024, b+336, 244576, 5140824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	Fn10157(m, b+1024, b+320, 677024, 5140896)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn10157(m, b+1152, b+304, 128016, 5140968)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cN
	Fn10157(m, b+1024, b+288, 244576, 5141040)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	Fn10157(m, b+1088, b+272, 128016, 5141112)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	i = Fn10049(m, B, 72)
	a = m.M
	o = d + i
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	Fn10109(m, i, C, b+256)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	Fn10109(m, i, 1, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(i)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	cS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	Fn8762(m, b+1024, b+224)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn3492(m, b+1024, a7, b+208)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cU
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if a9 == 0 {
		goto p
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	Fn9166(m, b+1024, b+192, 128016, b+176, 5141184, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c0
	Fn10157(m, b+1024, b+160, 244576, 5141256)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	Fn10157(m, b+1024, b+144, 677024, 5141328)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn10157(m, b+1024, b+128, 128040, 5141400)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ai
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	Fn10157(m, b+1024, b+112, 244576, 5141472)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn10157(m, b+1024, b+96, 128040, 5141544)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	j = Fn10049(m, B, 72)
	a = m.M
	p = d + j
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	Fn10109(m, j, D, b+80)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	Fn10109(m, j, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(j)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	db = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	Fn8761(m, b+1024, b+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ao
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn3492(m, b+1024, bh, b+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dd
	bj = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if bj == 0 {
		goto o
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	Fn9166(m, b+1024, b+16, 128040, b, 5141616, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
n:
	if S == 0 {
		goto d
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	aY = Fn10003(m, b+400)
	a = m.M
	if aY != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aY, aZ, L, c, f, a0, g, y, a1, N, O, P, a2, a3 int32
	var Q, h, a4, i, z, a5, R, S, T, a6, a7, a8, U, a9, ba, bb int32
	var bc, bd, be, bf, V, j, bg, k, A, bh, W, X, Y, bi, bj, bk int32
	var bl, bm, bn, Z, bo, bp, aa, bq, br, bs, ab, l, bt, n, B, bu int32
	var ac, ad, ae, bv, bw, af, o, bx, p, C, by, ag, ah, ai, bz, bA int32
	var bB, bC, aj, e, bD, q, D, bE, ak, al, am, an, bF, ao, r, bG int32
	var s, E, bH, ap, aq, ar, bI, bJ, bK, bL int32
	var d, bM, bN, bO, bP, bQ, bR, F, G, as, at, bS, bT, bU, bV, bW int64
	var bX, au, av, bY, bZ, b0, b1, H, aw, b2, b3, b4, b5, I, b6, b7 int64
	var b8, b9, ca, ax, cb, cc, cd, ay, ce, cf, az, cg, ch, ci, cj, ck int64
	var cl, cm, aA, aB, cn, co, t, u, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, aC, aD, aE, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, aF, aG, v, cL, cM, cN, aH, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var aI, aJ, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aK, aL, c6, c7 int64
	var aM, aN, w, x, c8, c9, da, db, dc, aO, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, J, K, dn, do, dp, dq, dr, ds, aP int64
	var dt, du, dv, dw, dx, aQ, aR, dy, aS, aT, aU, dz, dA, dB, dC, aV float64
	var aW, dD, dE, dF, dG, dH, dI, dJ, dK float64
	aX = m.G0
	b = aX - 3056
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+992)) < 131073 {
		goto e
	}
	Fn8678(m, b+992)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	d = 0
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
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bN
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto p
	}
	f = L
q:
	if f == 0 {
		g = L
		goto r
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a0
r:
	if g == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[21])))
	if int32(uint32(y)>>16) != g {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	N = c + a1
	O = y & 65535
	P = O << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bP
	du = *(*float64)(unsafe.Add(a, uint32(N+P+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = du
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	as = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = G
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
	Fn9870(m, b+3040, b+720, b+704, b+688)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Q = 0
	dv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto t
	}
	h = Q
u:
	if h == 0 {
		i = Q
		goto v
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a4
v:
	if i == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[22])))
	if int32(uint32(z)>>16) != i {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	R = c + a5
	S = z & 65535
	T = S << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bV
	dw = *(*float64)(unsafe.Add(a, uint32(R+T+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dw
w:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bZ
	Fn9881(m, b+928, b+656, b+640)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b1
	Fn10157(m, b+976, b+624, 132024, 3967296)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if H == 0 {
		goto x
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+976))
	U = base.I32_trunc_sat_f64_u(dx)
	if H != 7 {
		goto h
	}
	if U != 0 {
		goto h
	}
x:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aw
y:
	I = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b6
	if 1 < uint64(I+-1) {
		goto z
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto i
	}
b:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	af = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c2 == 7 {
		goto A
	}
	o = af
B:
	if o == 0 {
		p = af
		goto C
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bx
C:
	if p == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[23])))
	if int32(uint32(C)>>16) != p {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ag = c + by
	ah = C & 65535
	ai = ah << 3
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c3
	dG = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dG
D:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	Fn10157(m, b+3040, b+176, 127048, 3967872)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = w
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9933(m, b+3040, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bC == 0 {
		goto E
	}
	aj = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto F
	}
	e = aj
G:
	if e == 0 {
		q = aj
		goto H
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	q = bD
H:
	if q == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[24])))
	if int32(uint32(D)>>16) != q {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ak = c + bE
	al = D & 65535
	am = 3
	an = al << (uint(am) % 32)
	dI = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(ak+an+D&65528)+8)) = dI
	*(*uint8)(unsafe.Add(a, uint32(ak+al+an&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(am) {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = di
	ao = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto I
	}
	r = ao
J:
	if r == 0 {
		s = ao
		goto K
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bG
K:
	if s == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[25])))
	if int32(uint32(E)>>16) != s {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + bH
	aq = E & 65535
	ar = aq << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dk
	dK = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dK
L:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn9870(m, b+3040, b+32, b+16, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bK == 0 {
		goto M
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
N:
	m.G0 = b + 3056
	return
a:
	return
p:
	f = base.I32_trunc_sat_f64_u(dt)
	goto q
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bR
	Fn9162(m, b+3040, b+736, 444056, 3967152)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto s
t:
	h = base.I32_trunc_sat_f64_u(dv)
	goto u
g:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	Fn9162(m, b+3040, b+672, 444096, 3967224)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto w
h:
	if base.I32_wrap_i64(H) != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(c+U)))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(a9)
P:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b5
	goto y
O:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b3
	Fn9872(m, b+944, b+608)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto P
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	Fn10157(m, b+3040, b+576, 127048, 3967368)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cb
	if base.I32_wrap_i64(ax) != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	dy = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(dy))))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bd)
R:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(ay+-1) {
		goto S
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto d
	}
T:
	aU = float64(2)
U:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aU
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ci
	V = 0
	dz = *(*float64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cj == 7 {
		goto V
	}
	j = V
W:
	if j == 0 {
		k = V
		goto X
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bg
X:
	if k == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(A)>>16) != k {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	W = c + bh
	X = A & 65535
	Y = X << 3
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ck
	dA = *(*float64)(unsafe.Add(a, uint32(W+Y+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dA
Y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aA
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = co
	Fn10157(m, b+880, b+512, 132024, 3967512)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	t = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = t
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u
	cp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	cv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cw
	Fn9924(m, b+3040, b+496, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	Fn10157(m, b+3040, b+400, 132024, 3967584)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cA
	aC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if base.I32_wrap_i64(aC) != 4 {
		goto Z
	}
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aE
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aE
	Fn9070(m, b+3040, 1, b+368, b+352)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cE
aa:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	Fn9878(m, b+3040, b+336, b+320)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aF
	Fn10157(m, b+3040, b+304, 127232, 3967656)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cL
	if v == 0 {
		goto c
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aa = base.I32_trunc_sat_f64_u(dC)
	if v != 7 {
		goto ab
	}
	if aa == 0 {
		goto c
	}
ab:
	if base.I32_wrap_i64(v) != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	bq = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bq)
ad:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aH+-1) {
		goto ae
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto c
	}
	goto b
z:
	if I == 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b8
	bb = Fn10003(m, b+592)
	a = m.M
	if bb == 0 {
		goto b
	}
	goto i
Q:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cd
	Fn9872(m, b+960, b+560)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto R
d:
	aU = float64(1)
	goto U
S:
	if ay == 0 {
		goto d
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cf
	bf = Fn10003(m, b+544)
	a = m.M
	if bf != 0 {
		goto T
	}
	goto d
V:
	j = base.I32_trunc_sat_f64_u(dz)
	goto W
n:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	Fn9162(m, b+3040, b+528, 444672, 3967440)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Y
Z:
	if aC == 1 {
		Z = b + 912
		goto af
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	Fn9067(m, b+3040, b+384)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Z = b + 3040
af:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	dB = *(*float64)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_add(dB, float64(-1))
	goto aa
c:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	ab = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto ag
	}
	l = ab
ah:
	if l == 0 {
		n = ab
		goto ai
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bt
ai:
	if n == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[27])))
	if int32(uint32(B)>>16) != n {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ac = c + bu
	ad = B & 65535
	ae = ad << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cT
	dE = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = dE
aj:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aI
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cW
	Fn9870(m, b+3040, b+240, b+224, b+208)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
ac:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	Fn9872(m, b+864, b+288)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ad
ae:
	if aH == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	bs = Fn10003(m, b+272)
	a = m.M
	if bs != 0 {
		goto b
	}
	goto c
ag:
	l = base.I32_trunc_sat_f64_u(dD)
	goto ah
o:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	Fn9162(m, b+3040, b+256, 444216, 3967728)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto aj
A:
	o = base.I32_trunc_sat_f64_u(dF)
	goto B
j:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c5
	Fn9162(m, b+3040, b+192, 444672, 3967800)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto D
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e = base.I32_trunc_sat_f64_u(dH)
	goto G
k:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	Fn9166(m, b+3040, b+80, 444168, b+64, 3967944, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto l
I:
	r = base.I32_trunc_sat_f64_u(dJ)
	goto J
m:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dm
	Fn9162(m, b+3040, b+48, 444336, 3968016)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto L
M:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	goto N
}
func Fn3453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aP, b, aQ, aR, P, c, g, aS, h, y, aT, Q, R, S, aU, aV int32
	var T, i, aW, j, z, aX, U, V, W, aY, aZ, k, X, a0, a1, l int32
	var a2, n, A, a3, Y, Z, aa, a4, a5, a6, a7, a8, o, p, ab, a9 int32
	var q, B, ba, ac, ad, ae, bb, bc, bd, be, bf, r, s, af, bg, bh int32
	var bi, bj, t, C, bk, ag, ah, ai, bl, bm, bn, bo, bp, bq, aj, u int32
	var br, v, D, bs, ak, al, am, bt, an, e, bu, ao, bv, bw, bx, by int32
	var bz, ap, w, bA, x, E, bB, aq, ar, as, bC, bD, bE int32
	var d, bF, bG, bH, bI, at, au, bJ, bK, bL, bM, bN, bO, F, G, av int64
	var aw, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, H int64
	var I, ax, ay, b3, b4, az, b5, b6, b7, b8, aA, b9, J, ca, cb, cc int64
	var aB, aC, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aD, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, K, L, aE int64
	var aF, cD, cE, aG, cF, cG, cH, cI, aH, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, f, aI, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, N, O, aJ, aK, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, aL, aM, dm, dn, do, dp, aN, aO, dq, dr float64
	var ds, dt, du float64
	aP = m.G0
	b = aP - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aQ-(b+1088)) < 131073 {
		goto c
	}
	Fn8678(m, b+1088)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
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
	P = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto o
	}
	g = P
p:
	if g == 0 {
		h = P
		goto q
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aS
q:
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(y)>>16) != h {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Q = c + aT
	R = y & 65535
	S = R << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bG
	dh = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dh
r:
	at = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = at
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bK
	Fn9881(m, b+1072, b+736, b+720)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = 0
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto s
	}
	i = T
t:
	if i == 0 {
		j = T
		goto u
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aW
u:
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[29])))
	if int32(uint32(z)>>16) != j {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	U = c + aX
	V = z & 65535
	W = V << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	dj = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dj
v:
	F = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	av = 4638777984935788544
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = av
	Fn9870(m, b+896, b+688, b+672, b+656)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bS
	k = 0
	X = Fn10106(m, k, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+X))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(X)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if a0 == k {
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	Fn9166(m, b+1024, b+640, 123848, b+624, 3145848, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bY
	dk = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 7 {
		goto x
	}
	l = 0
y:
	if l == 0 {
		n = k
		goto z
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a2
z:
	if n == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[30])))
	if int32(uint32(A)>>16) != n {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Y = c + a3
	Z = A & 65535
	aa = Z << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	dl = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dl
A:
	H = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	ax = 4635400285215260672
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	Fn9870(m, b+864, b+592, b+576, b+560)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(az+-1) {
		goto B
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto g
	}
b:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cM
	aj = 0
	dq = *(*float64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN == 7 {
		goto C
	}
	u = aj
D:
	if u == 0 {
		v = aj
		goto E
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = br
E:
	if v == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[31])))
	if int32(uint32(D)>>16) != v {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ak = c + bs
	al = D & 65535
	am = al << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cO
	dr = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dr
F:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cS
	an = 5
	Fn9120(m, b+1008, an)
	a = m.M
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	e = c + base.I32_trunc_sat_f64_u(ds)
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = 33686018
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = f
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if ao != 0 {
		goto G
	}
	bv = Fn10115(m, 278608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bv)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	Fn9394(m, b+896, b+176, 2215896, b+160)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
H:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	Fn9870(m, b+992, b+144, b+128, b+112)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if by == 0 {
		goto I
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	Fn9166(m, b+896, b+96, 127048, b+80, 3146352, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c7
	ap = 0
	dt = *(*float64)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c8 == 7 {
		goto J
	}
	w = ap
K:
	if w == 0 {
		x = ap
		goto L
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bA
L:
	if x == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[33])))
	if int32(uint32(E)>>16) != x {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aq = c + bB
	ar = E & 65535
	as = ar << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c9
	du = *(*float64)(unsafe.Add(a, uint32(aq+as+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = du
j:
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = O
	aJ = 4681846954907402240
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		m.G0 = b + 3136
		return
	}
a:
	return
o:
	g = base.I32_trunc_sat_f64_u(dg)
	goto p
d:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	Fn9162(m, b+896, b+752, 244960, 3145704)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto r
s:
	i = base.I32_trunc_sat_f64_u(di)
	goto t
e:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	Fn9162(m, b+896, b+704, 267928, 3145776)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto v
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l = base.I32_trunc_sat_f64_u(dk)
	goto y
f:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	Fn9162(m, b+896, b+608, 264544, 3145920)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto A
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b8
	Fn10157(m, b+976, b+528, 123848, 3146064)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if aA == 0 {
		goto k
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	dm = *(*float64)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 == 7 {
		goto M
	}
	o = 0
N:
	p = c + o
	J = aA
O:
	dn = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ab = base.I32_trunc_sat_f64_u(dn)
	if J != 7 {
		goto P
	}
	if ab == 0 {
		goto k
	}
P:
	if o != 0 {
		goto Q
	}
	q = 0
R:
	if q == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+3146136+q<<2&28)))
	if int32(uint32(B)>>16) != q {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = c + ba
	ad = B & 65535
	ae = ad << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ca
	do = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = do
S:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ce
	Fn9881(m, b+944, b+496, b+480)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if base.I32_wrap_i64(J) != 72 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	if bd == 0 {
		goto U
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cg
	Fn10157(m, b+928, b+400, 111680, 3146208)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	Fn9870(m, b+896, b+384, b+368, b+352)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
m:
	if o != 0 {
		goto V
	}
	t = 0
W:
	if t == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+3145992+t<<2&28)))
	if int32(uint32(C)>>16) != t {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ag = c + bk
	ah = C & 65535
	ai = ah << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	dp = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dp
X:
	K = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	aE = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cD
	Fn9870(m, b+816, b+272, b+256, b+240)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(aG+-1) {
		goto Y
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto b
	}
Z:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	Fn10157(m, b+976, b+208, 123848, 3146064)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if base.B2i32(aH == 0) == 0 {
		J = aH
		goto O
	}
k:
	Fn10017(m, 42, 97192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if az == 0 {
		goto b
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b6
	a6 = Fn10003(m, b+544)
	a = m.M
	if a6 == 0 {
		goto b
	}
	goto g
M:
	o = base.I32_trunc_sat_f64_u(dm)
	goto N
Q:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	q = a9
	goto R
l:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cc
	Fn9162(m, b+896, b+512, 277824, 3146136)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto S
T:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	Fn10157(m, b+912, b+464, 111680, 6201240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	Fn9870(m, b+896, b+448, b+432, b+416)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto m
U:
	r = Fn10049(m, a8, 72)
	a = m.M
	s = c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	cn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	Fn10109(m, r, af, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(r)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aD
	cp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cr
	Fn9301(m, b+896, b+320, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto m
V:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	t = bj
	goto W
n:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cC
	Fn9162(m, b+896, b+288, 264544, 3145992)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto X
Y:
	if aG == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	bn = Fn10003(m, b+224)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto Z
C:
	u = base.I32_trunc_sat_f64_u(dq)
	goto D
h:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	Fn9162(m, b+896, b+192, 277856, 3146280)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ao)
	goto H
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	w = base.I32_trunc_sat_f64_u(dt)
	goto K
i:
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = db
	Fn9162(m, b+896, b+64, 245008, 3146424)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aZ, b, a0, a1, O, c, e, a2, f, y, a3, P, Q, R, a4, a5 int32
	var a6, a7, S, a8, a9, ba, bb, T, g, bc, h, z, bd, U, V, W int32
	var be, bf, X, i, bg, j, A, bh, Y, Z, aa, bi, bj, bk, ab, k int32
	var bl, l, B, bm, ac, ad, ae, bn, bo, bp, af, bq, ag, n, br, o int32
	var C, bs, ah, ai, aj, bt, bu, bv, ak, p, bw, q, D, bx, al, am int32
	var an, by, bz, bA, ao, r, bB, s, E, bC, ap, aq, ar, bD, as, bE int32
	var bF, at, t, bG, u, F, bH, au, av, aw, bI, bJ, bK, bL, bM, bN int32
	var d, bO, bP, bQ, bR, G, H, bS, bT, bU, bV, ax, ay, bW, bX, bY int64
	var bZ, b0, b1, az, b2, aA, b3, b4, b5, b6, b7, v, b8, b9, ca, cb int64
	var cc, cd, aB, ce, cf, cg, ch, ci, cj, I, J, aC, aD, ck, cl, cm int64
	var cn, co, cp, cq, cr, aE, aF, K, cs, ct, cu, aG, cv, cw, cx, cy int64
	var cz, aH, aI, cA, cB, cC, cD, cE, cF, aJ, cG, cH, cI, cJ, cK, cL int64
	var cM, aK, aL, w, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, L, N int64
	var cX, cY, cZ, c0, c1, c2, aM, c3, c4, c5, c6, aN, aO, aP, c7, c8 int64
	var c9, da, db, dc, dd, de, df, aQ, aR, dg, dh, x, di, dj, dk, dl int64
	var dm, dn, aS, aT, do, dp, dq, dr, ds, dt, du, dv, aU int64
	var dw, dx, dy, dz, dA, aV, aW, dB, dC, dD, dE, aX, aY, dF, dG, dH float64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR float64
	aZ = m.G0
	b = aZ - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a0-(b+1152)) < 131073 {
		goto e
	}
	Fn8678(m, b+1152)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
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
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bO == 7 {
		goto q
	}
	e = O
r:
	if e == 0 {
		f = O
		goto s
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a2
s:
	if f == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(y)>>16) != f {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	P = c + a3
	Q = y & 65535
	R = Q << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bP
	dx = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dx
t:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	Fn9870(m, b+1136, b+768, b+752, b+736)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ax == 0 {
		goto u
	}
	if ax != 7 {
		goto g
	}
	dy = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dy) != 0 {
		goto g
	}
u:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ay
v:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b1
	a7 = Fn10129(m, b+704, 104256, 12)
	a = m.M
	if a7 == 0 {
		goto w
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = az
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b2
	if base.I32_wrap_i64(az) != 0 {
		goto x
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dz) == 0 {
		goto c
	}
x:
	S = c + l1
	dA = *(*float64)(unsafe.Add(a, uint32(S)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dA
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(S)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	Fn10157(m, b+1056, b+688, 447336, 3915096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
	Fn10157(m, b+1008, b+672, 3152, 3915168)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	Fn9876(m, b+896, b+656, b+640, b+624, b+608)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aB+-1) {
		goto y
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto h
	}
c:
	ao = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c3 == 7 {
		goto z
	}
	r = ao
A:
	if r == 0 {
		s = ao
		goto B
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bB
B:
	if s == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[35])))
	if int32(uint32(E)>>16) != s {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ap = c + bC
	aq = E & 65535
	ar = aq << 3
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c4
	dO = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dO
C:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aN
	as = c + l1
	dP = *(*float64)(unsafe.Add(a, uint32(as)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dP
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(as)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	Fn10157(m, b+864, b+480, 447360, 3915384)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = db
	Fn10157(m, b+992, b+464, 3152, 3915456)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	at = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dc == 7 {
		goto D
	}
	t = at
E:
	if t == 0 {
		u = at
		goto F
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bG
F:
	if u == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[36])))
	if int32(uint32(F)>>16) != u {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	au = c + bH
	av = F & 65535
	aw = av << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dd
	dR = *(*float64)(unsafe.Add(a, uint32(au+aw+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dR
G:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	Fn10157(m, b+960, b+432, 447736, 3915600)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dh
	Fn10157(m, b+944, b+416, 446632, 3915672)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	di = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	Fn9876(m, b+928, b+400, b+384, b+368, b+352)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aT
	do = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dq
	Fn9876(m, b+864, b+336, b+320, b+304, b+288)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
H:
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bN == 0 {
		goto I
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
b:
	m.G0 = b + 3200
	return
a:
	return
q:
	e = base.I32_trunc_sat_f64_u(dw)
	goto r
f:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	Fn9162(m, b+1120, b+784, 447672, 3914952)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto t
g:
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	Fn10157(m, b+1104, b+720, 97528, 3915024)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bZ
	goto v
w:
	X = 0
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if co == 7 {
		goto J
	}
	i = X
K:
	if i == 0 {
		j = X
		goto L
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bg
L:
	if j == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[37])))
	if int32(uint32(A)>>16) != j {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Y = c + bh
	Z = A & 65535
	aa = Z << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cp
	dE = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dE
M:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aE
	Fn10157(m, b+864, b+256, 444368, 3915816)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cs
	if 1 < uint64(K+-1) {
		goto N
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) != 1 {
		goto d
	}
l:
	af = c + l1
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(af)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cG
	dI = *(*float64)(unsafe.Add(a, uint32(af)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = dI
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	Fn10157(m, b+1088, b+160, 3152, 3915960)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ag = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cJ == 7 {
		goto O
	}
	n = ag
P:
	if n == 0 {
		o = ag
		goto Q
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = br
Q:
	if o == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[38])))
	if int32(uint32(C)>>16) != o {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ah = c + bs
	ai = C & 65535
	aj = ai << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cK
	dK = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dK
R:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	Fn10157(m, b+1040, b+128, 447736, 3916104)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn9876(m, b+912, b+112, b+96, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l3)))
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT == 7 {
		goto S
	}
	p = ak
T:
	if p == 0 {
		q = ak
		goto U
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bw
U:
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[39])))
	if int32(uint32(D)>>16) != q {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	al = c + bx
	am = D & 65535
	an = am << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cU
	dM = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dM
V:
	L = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c0
	Fn9870(m, b+864, b+32, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto W
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto b
h:
	T = 0
	dB = *(*float64)(unsafe.Add(a, uint32(l3)))
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cg == 7 {
		goto X
	}
	g = T
Y:
	if g == 0 {
		h = T
		goto Z
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bc
Z:
	if h == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[40])))
	if int32(uint32(z)>>16) != h {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	U = c + bd
	V = z & 65535
	W = V << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	dC = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dC
aa:
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	aC = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aC
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = J
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cn
	Fn9876(m, b+864, b+560, b+544, b+528, b+512)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto H
y:
	if aB == 0 {
		goto c
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	bb = Fn10003(m, b+592)
	a = m.M
	if bb == 0 {
		goto c
	}
	goto h
X:
	g = base.I32_trunc_sat_f64_u(dB)
	goto Y
o:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	Fn9162(m, b+864, b+576, 241168, 3915240)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aa
J:
	i = base.I32_trunc_sat_f64_u(dD)
	goto K
k:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cr
	Fn9162(m, b+864, b+272, 444352, 3915744)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto M
d:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aG
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cv
	if base.I32_wrap_i64(aG) != 0 {
		goto ab
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto l
	}
ab:
	ab = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l3)))
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cw == 7 {
		goto ac
	}
	k = ab
ad:
	if k == 0 {
		l = ab
		goto ae
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bl
ae:
	if l == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[41])))
	if int32(uint32(B)>>16) != l {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ac = c + bm
	ad = B & 65535
	ae = ad << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	dH = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dH
af:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aH
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn9870(m, b+864, b+208, b+192, b+176)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp == 0 {
		goto ag
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto b
N:
	if K == 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	bk = Fn10003(m, b+240)
	a = m.M
	if bk != 0 {
		goto l
	}
	goto d
ac:
	k = base.I32_trunc_sat_f64_u(dG)
	goto ad
p:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	Fn9162(m, b+864, b+224, 241168, 3915888)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto af
ag:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
O:
	n = base.I32_trunc_sat_f64_u(dJ)
	goto P
m:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cM
	Fn9162(m, b+864, b+144, 444352, 3916032)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto R
S:
	p = base.I32_trunc_sat_f64_u(dL)
	goto T
n:
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cW
	Fn9162(m, b+864, b+48, 241168, 3916176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto V
W:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	goto b
z:
	r = base.I32_trunc_sat_f64_u(dN)
	goto A
i:
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c6
	Fn9162(m, b+864, b+496, 241168, 3915312)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto C
D:
	t = base.I32_trunc_sat_f64_u(dQ)
	goto E
j:
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	Fn9162(m, b+864, b+448, 444352, 3915528)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto G
I:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
}
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ay, b, az, aA, i, c, d, aB, aC, aD, t, u, aE, v, aF, w int32
	var x, aG, aH, aI, y, aJ, aK, z, A, aL, B, aM, aN, C, q, aO int32
	var aP, g, aQ, aR, D, aS, aT, E, aU, aV, aW, F, aX, aY, G, aZ int32
	var a0, a1, H, a2, a3, a4, r, a5, a6, a7, a8, I, a9, J, K, ba int32
	var L, s, bb, bc, h, bd int32
	var e, N, O, be, bf, bg, bh, bi, bj, bk, bl, P, Q, R, S, T int64
	var U, bm, bn, V, j, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, W, X, bL, bM int64
	var Y, k, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, Z, l, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var aa, ab, cf, cg, ac, n, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, ad, o, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, ae, af, cH, cI, ag, p, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, ah, ai, cW, cX, aj, ak, cY, cZ, c0, c1, al int64
	var am, c2, c3, an, f, ao, ap, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, aq, ar, as, at, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt int64
	var du, au, av, dv, dw, dx, dy, dz, dA, dB, aw, ax float64
	ay = m.G0
	b = ay - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1616) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+1616)) < 131073 {
		goto h
	}
	Fn8678(m, b+1616)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
h:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if i|128 != 195 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	du = *(*float64)(unsafe.Add(a, uint32(l5)))
	d = c + base.I32_trunc_sat_f64_u(du)
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aB {
	case 0:
		goto f
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if r < 6 {
		goto g
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dB) == 0) != 0 {
		goto g
	}
	if r|128 == 195 {
		goto g
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aj
	ak = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ak
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn9293(m, b+1600, b+128, b+112)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
o:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = al
	am = 4691791625263775744
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	Fn9233(m, b+1584, b+96, b+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	ap = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	Fn9125(m, b+1312, b+64, b+48, b+32, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	Fn10015(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	m.G0 = b + 3664
	return
p:
	I = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(I&-5) < 3 {
		goto i
	}
	if I&-129 == 67 {
		goto i
	}
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = db
	Fn10157(m, b+1584, b+416, 312776, 4218000)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dd
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	J = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	K = base.B2i32(2 < uint32(J&-5)) & base.B2i32(J&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(K)
	if K == 0 {
		goto q
	}
	de = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = df
	Fn10157(m, b+1456, b+400, 312776, 4218072)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ar
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l6))) = ar
q:
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	as = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l6)))
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if at != 1 {
		goto r
	}
	h = base.B2i32(as != 1) | base.F64_ne(aw, ax)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(h)
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bd == 0 {
		goto s
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	Fn10004(m, l0, b+320, b+304)
	a = m.M
	goto a
t:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	goto a
u:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ah
	ai = 4683500620395577344
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ai
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	a4 = Fn10130(m, b+448, b+432)
	a = m.M
	if a4 != 0 {
		goto p
	}
	goto c
v:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	af = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = af
	cH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	a1 = Fn10130(m, b+1248, b+1232)
	a = m.M
	if a1 == 0 {
		goto c
	}
	H = c + l1
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(H)+304)))
	dA = *(*float64)(unsafe.Add(a, uint32(H)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dA
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = p
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cP
	Fn9933(m, b+1568, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto w
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cT
	Fn10004(m, l0, b+1136, b+1120)
	a = m.M
	goto a
x:
	G = c + l1
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(G)+288)))
	dz = *(*float64)(unsafe.Add(a, uint32(G)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dz
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	Fn9933(m, b+1568, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto y
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cE
	Fn10004(m, l0, b+704, b+688)
	a = m.M
	goto a
z:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aa
	ab = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ab
	cf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	aW = Fn10130(m, b+1104, b+1088)
	a = m.M
	if aW == 0 {
		goto c
	}
	F = c + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(F)+272)))
	dy = *(*float64)(unsafe.Add(a, uint32(F)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dy
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = n
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cn
	Fn9933(m, b+1568, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto A
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	Fn10004(m, l0, b+992, b+976)
	a = m.M
	goto a
B:
	E = c + l1
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(E)+256)))
	dx = *(*float64)(unsafe.Add(a, uint32(E)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dx
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b8
	Fn9933(m, b+1568, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aV == 0 {
		goto C
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cc
	Fn10004(m, l0, b+592, b+576)
	a = m.M
	goto a
D:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	goto a
f:
	D = c + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(D)+176)))
	dw = *(*float64)(unsafe.Add(a, uint32(D)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dw
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn9933(m, b+1568, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto E
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bX
	Fn10004(m, l0, b+480, b+464)
	a = m.M
	goto a
F:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = W
	X = 4683498971128135680
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = X
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	aR = Fn10130(m, b+816, b+800)
	a = m.M
	if aR == 0 {
		goto c
	}
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_s(g)
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aQ == 0 {
		goto t
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto a
G:
	C = base.I32_wrap_i64(R)
	q = base.I32_wrap_i64(S)
	if q&-129 != 67 {
		goto j
	}
	if C&-129 != 67 {
		goto j
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	aO = Fn10130(m, b+192, b+176)
	a = m.M
	g = aO
	goto d
m:
	if i != 195 {
		goto H
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = aJ
I:
	A = z & 65535
	switch A + -60 {
	case 0:
		goto v
	case 1:
		goto F
	case 2:
		goto z
	default:
	}
	if A != 33 {
		goto c
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = T
	U = 4683500070639763456
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = U
	bm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	aL = Fn10130(m, b+960, b+944)
	a = m.M
	if aL == 0 {
		goto c
	}
	B = c + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(B)+240)))
	dv = *(*float64)(unsafe.Add(a, uint32(B)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = dv
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	Fn9933(m, b+1568, b+928, b+912, b+896, b+880, b+864)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto D
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	Fn10004(m, l0, b+848, b+832)
	a = m.M
	goto a
l:
	if i != 195 {
		goto J
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = aH
K:
	switch y&65535 + -60 {
	case 0:
		goto x
	case 1:
		goto f
	case 2:
		goto B
	default:
		goto c
	}
n:
	if i != 195 {
		goto L
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	t = aC
M:
	u = t & 65535
	if u == 33 {
		goto u
	}
	if u != 61 {
		goto c
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = N
	O = 4683499520883949568
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = O
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	aE = Fn10130(m, b+288, b+272)
	a = m.M
	if aE == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(v&-5) < 3 {
		goto k
	}
	if v&-129 == 67 {
		goto k
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	Fn10157(m, b+1584, b+256, 312776, 4217856)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bj
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 2
	w = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	x = base.B2i32(2 < uint32(w&-5)) & base.B2i32(w&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(x)
	if x == 0 {
		goto N
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	Fn10157(m, b+1456, b+240, 312776, 4217928)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Q
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l6))) = Q
N:
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	R = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	av = *(*float64)(unsafe.Add(a, uint32(l6)))
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if S != 1 {
		goto G
	}
	g = base.B2i32(R == 1) & base.F64_eq(au, av)
	goto d
L:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	t = aD
	goto M
J:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = aI
	goto K
H:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = aK
	goto I
j:
	if q != C {
		g = 0
		goto d
	}
	if q == 4 {
		bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
		bF = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
		bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
		aP = Fn10146(m, b+224, b+208)
		a = m.M
		g = base.B2i32(aP == 0)
		goto d
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(au) == base.I32_trunc_sat_f64_u(av))
	goto d
E:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto a
C:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto a
A:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto a
y:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto a
w:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cV
	goto a
g:
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c1
	goto o
r:
	L = base.I32_wrap_i64(as)
	s = base.I32_wrap_i64(at)
	if s&-129 != 67 {
		goto O
	}
	if L&-129 == 67 {
		dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = di
		dj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
		bb = Fn10130(m, b+352, b+336)
		a = m.M
		h = base.B2i32(bb == 0)
		goto e
	}
O:
	if s != L {
		h = 1
		goto e
	}
	if s == 4 {
		dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = dl
		dm = *(*int64)(unsafe.Add(a, uint32(l6)))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = dn
		bc = Fn10146(m, b+384, b+368)
		a = m.M
		h = base.B2i32(bc != 0)
		goto e
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(aw) != base.I32_trunc_sat_f64_u(ax))
	goto e
s:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto a
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aO, a, aP, aQ, aR, aS, aT, D, aU, aV, aW, E, aX, aY, aZ, F int32
	var a0, G, H, s, l, a1, a2, a3, a4, f, I, a5, n, J, a6, a7 int32
	var a8, K, d, a9, L, ba, bb, bc, t, bd, be, N, bf, bg, bh, bi int32
	var bj, bk, u, v, bl, bm, bn, bo, O, P, w, bp, bq, j, Q, R int32
	var br, bs, bt, S, T, U, V, W, bu, X, Y, bv, Z, bw int32
	var c, aa, bx, by, ab, ac, bz, bA, ad, bB, bC, ae, af, bD, bE, x int64
	var bF, ag, ah, bG, bH, bI, bJ, bK, bL, ai, aj, bM, bN, y, bO, ak int64
	var al, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, o, b7, am, z, b8, b9, ca, cb, cc, cd, ce, an, ao int64
	var cf, cg, ap, ch, ci, aq, cj, ck, cl, A, cm, cn, co, cp, cq, cr int64
	var cs, ar, ct, cu, cv, cw, cx, cy, as, cz, at, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, au, av, aw, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, ax, B, dB, dC, ay, k, dD, dE, az, e, p, aA, q, aB float64
	var r, aC, g, i, aD, dF, dG, dH, aE, dI, aF, aG, dJ, dK, aH, dL float64
	var dM, dN, aI, aJ, aK, dO, aL, dP, dQ, dR, dS, h, dT, dU, aM, C float64
	var aN float64
	aO = m.G0
	a = aO - 3200
	m.G0 = a
	if 33030144 <= uint32(a+1136) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aP-(a+1136)) < 131073 {
		goto e
	}
	Fn8678(m, a+1136)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	Fn9878(m, a+1120, a+784, a+768)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	if base.I32_wrap_i64(ab) != 4 {
		goto j
	}
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ac
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bA
	ad = 4645040803167600640
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ac
	Fn9070(m, a+1104, 3, a+736, a+720)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	B = dz
k:
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ae
	af = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = af
	bD = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = af
	Fn9878(m, a+896, a+704, a+688)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = x
	bF = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bF
	if base.I32_wrap_i64(x) != 4 {
		goto l
	}
	ag = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ah
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ah
	Fn9070(m, a+896, 3, a+656, a+640)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bJ
	dB = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	k = dB
m:
	ai = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ai
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aj
	bM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aj
	Fn9878(m, a+896, a+624, a+608)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = y
	bO = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bO
	if base.I32_wrap_i64(y) != 4 {
		goto n
	}
	ak = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ak
	al = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = al
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = al
	Fn9070(m, a+896, 3, a+576, a+560)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bS
	dD = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	e = dD
o:
	if base.F64_ne(k, float64(0)) != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_mul(e, float64(255))
	a0 = 3
	G = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	H = int32(*(*uint16)(unsafe.Add(b, uint32(G<<1)+uint32(_consts[3]))))
	s = G * 12
	l = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[5])))
	if uint32(a1) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(s)+uint32(_consts[4]))) = l + H
	a2 = *(*int32)(unsafe.Add(b, _consts[6]))
	a3 = 72
	*(*uint8)(unsafe.Add(b, uint32(a2+int32(uint32(l)>>4)))) = uint8(a3)
	f = l
r:
	I = 0
	a5 = *(*int32)(unsafe.Add(b, _consts[1]))
	n = a5 + f
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = a0
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = f + 16
	*(*int32)(unsafe.Add(b, uint32(n))) = I
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bW
	J = 0
	Fn10109(m, f, J, a+64)
	b = m.M
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bY
	Fn10109(m, f, 1, a+48)
	b = m.M
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b0
	Fn10109(m, f, 2, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(f)
	a6 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a6 == J {
		goto s
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b4
	Fn10004(m, l0, a+16, a)
	b = m.M
c:
	m.G0 = a + 3200
	return
a:
	return
j:
	if ab == 1 {
		D = a + 1120
		goto t
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bC
	Fn9067(m, a+896, a+752)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	D = a + 896
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	dA = *(*float64)(unsafe.Add(b, uint32(D)))
	ax = base.F64_div(dA, float64(360))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = ax
	B = ax
	goto k
l:
	if x == 1 {
		E = a + 1120
		goto u
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bL
	Fn9067(m, a+896, a+672)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	E = a + 896
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	dC = *(*float64)(unsafe.Add(b, uint32(E)))
	ay = base.F64_div(dC, float64(100))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = ay
	k = ay
	goto m
n:
	if y == 1 {
		F = a + 1120
		goto v
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bU
	Fn9067(m, a+896, a+592)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = a + 896
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	dE = *(*float64)(unsafe.Add(b, uint32(F)))
	az = base.F64_div(dE, float64(100))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = az
	e = az
	goto o
p:
	if base.F64_lt(e, float64(0.5)) == 0 {
		goto w
	}
	p = base.F64_mul(base.F64_add(k, float64(1)), e)
x:
	*(*float64)(unsafe.Add(b, uint32(a)+1072)) = p
	aA = base.F64_add(e, e)
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = aA
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_sub(aA, p)
	o = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = o
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = b7
	a7 = Fn10115(m, 582664)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_convert_i32_u(a7)
	a8 = 0
	K = *(*int32)(unsafe.Add(b, _consts[1]))
	d = a8
y:
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = B
	q = base.F64_add(B, base.F64_mul(base.F64_convert_i32_s(d+-1), float64(-0.3333333333333333)))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = q
	if base.F64_lt(q, float64(0)) == 0 {
		r = q
		goto z
	}
	aB = base.F64_add(q, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = aB
	r = aB
z:
	if base.F64_gt(r, float64(1)) == 0 {
		g = r
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 1
	aC = base.F64_add(r, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = aC
	g = aC
A:
	i = base.F64_convert_i32_u(d)
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	aD = base.F64_mul(g, float64(6))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = aD
	if base.F64_lt(aD, float64(1)) == 0 {
		goto B
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = z
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b8
	if base.I32_wrap_i64(z) == 4 {
		goto C
	}
	if z == 1 {
		L = a + 1088
		goto D
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ca
	Fn9067(m, a+896, a+416)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = a + 896
D:
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	dF = *(*float64)(unsafe.Add(b, uint32(L)))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_sub(p, dF)
	t = a + 1008
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	dG = *(*float64)(unsafe.Add(b, uint32(t)))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_mul(dG, float64(6))
E:
	dH = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aE = base.F64_mul(dH, g)
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = aE
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aq
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if cj != aq {
		goto F
	}
	dI = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	aL = base.F64_add(dI, aE)
G:
	at = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = aL
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = i
	u = a + 1024
g:
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	dP = *(*float64)(unsafe.Add(b, uint32(u)))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_mul(dP, float64(255))
H:
	v = *(*int32)(unsafe.Add(b, uint32(a)+1128))
	if v == 72 {
		goto I
	}
	if v == 81 {
		goto J
	}
	if v != 0 {
		goto K
	}
	Fn10017(m, 42, 96824)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a4 = Fn10019(m, H, 72)
	b = m.M
	f = a4
	goto r
s:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b6
	goto c
w:
	p = base.F64_sub(base.F64_add(k, e), base.F64_mul(e, k))
	goto x
L:
	bw = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bw == 0 {
		goto M
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dw
	Fn10004(m, l0, a+96, a+80)
	b = m.M
	goto c
b:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = i
	au = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if base.I32_wrap_i64(au) != 4 {
		goto N
	}
	av = 4643176031446892544
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = av
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aw
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aw
	Fn9070(m, a+896, 2, a+272, a+256)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cT
	goto H
F:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cN
	Fn9558(m, a+1024, a+320, a+304)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
O:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cJ
	goto b
P:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cF
	Fn9558(m, a+896, a+448, a+432)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cH
	goto b
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	aF = base.F64_add(g, g)
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = aF
	if base.F64_lt(aF, float64(1)) == 0 {
		goto Q
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cl
	goto b
C:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ce
	Fn9070(m, a+1008, 1, a+400, a+384)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if base.I32_wrap_i64(an) != 4 {
		goto R
	}
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ao
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cg
	ap = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ao
	Fn9070(m, a+992, 2, a+352, a+336)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto E
R:
	if an == 1 {
		t = a + 1008
		goto f
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ci
	Fn9067(m, a+896, a+368)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = a + 896
	goto f
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	aG = base.F64_mul(g, float64(3))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = aG
	if base.F64_lt(aG, float64(2)) == 0 {
		goto O
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = A
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cm
	if base.I32_wrap_i64(A) != 4 {
		goto S
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cq
	Fn9070(m, a+976, 1, a+528, a+512)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
T:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	aH = base.F64_sub(float64(0.6666666666666666), g)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = aH
	ar = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if base.I32_wrap_i64(ar) != 4 {
		goto U
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cw
	Fn9070(m, a+896, 2, a+480, a+464)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(b, uint32(a)+896))
	aJ = dL
V:
	aK = base.F64_mul(aJ, float64(6))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = aK
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = as
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if cz != as {
		goto P
	}
	dO = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aL = base.F64_add(aK, dO)
	goto G
S:
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	if A == 1 {
		N = a + 1088
		goto W
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cs
	Fn9067(m, a+896, a+544)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	N = a + 896
W:
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	dK = *(*float64)(unsafe.Add(b, uint32(N)))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_sub(dJ, dK)
	goto T
U:
	if ar != 1 {
		goto X
	}
	dM = *(*float64)(unsafe.Add(b, uint32(a)+976))
	aI = dM
Y:
	aJ = base.F64_mul(aI, aH)
	goto V
X:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cy
	Fn9067(m, a+896, a+496)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	dN = *(*float64)(unsafe.Add(b, uint32(a)+896))
	aI = dN
	goto Y
N:
	if au == 1 {
		u = a + 1024
		goto g
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cV
	Fn9067(m, a+896, a+288)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	u = a + 896
	goto g
d:
	Z = d + 1
	if Z != 3 {
		d = Z
		goto y
	}
	goto L
K:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dq
	Fn9292(m, a+896, a+144, a+128, a+112)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ds
	goto d
J:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if da != 1 {
		goto Z
	}
	dR = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	h = dR
aa:
	if base.F64_ne(i, i) != 0 {
		goto h
	}
	dT = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	O = K + base.I32_trunc_sat_f64_u(dT)
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != -1 {
		W = P
		goto ab
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dg
	w = a + 224
	bp = 0
	bq = m.G0
	j = bq - 16
	m.G0 = j
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	dU = *(*float64)(unsafe.Add(b, uint32(w)))
	R = Q + base.I32_trunc_sat_f64_u(dU)
	br = *(*int32)(unsafe.Add(b, uint32(R)+4))
	bs = *(*int32)(unsafe.Add(b, uint32(R)+8))
	bt = *(*int32)(unsafe.Add(b, uint32(br-bs+Q)))
	if bt&2147483647 == 2147483646 {
		V = bp
		goto ac
	}
	dh = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(j))) = di
	S = Fn9061(m, j)
	b = m.M
	T = 0
	if T < S {
		goto ad
	}
	U = T
ae:
	V = U
ac:
	m.G0 = j + 16
	W = V
ab:
	if uint32(W) <= uint32(d) {
		goto h
	}
	bu = *(*int32)(unsafe.Add(b, uint32(O)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
ag:
	*(*uint8)(unsafe.Add(b, uint32(K+4+(d+bu)))) = uint8(Y)
h:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dk
	goto d
I:
	if d == 2147483647 {
		goto i
	}
	if base.F64_ne(i, i) != 0 {
		goto i
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cX
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	Fn10112(m, base.I32_trunc_sat_f64_u(dQ), d, a+160)
	b = m.M
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cZ
ah:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c9
	goto d
i:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c5
	Fn9292(m, a+896, a+208, a+192, a+176)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c7
	goto ah
Z:
	bn = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if bn != 1 {
		goto ai
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dc
aj:
	dS = *(*float64)(unsafe.Add(b, uint32(a)+896))
	h = dS
	goto aa
ai:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = de
	Fn9062(m, a+896, a+240)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aj
ad:
	U = S
	goto ae
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		X = 0
		goto ak
	}
	aM = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aM)), h)
	if base.F64_lt(C, float64(0)) != 0 {
		goto al
	}
	aN = C
am:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
ak:
	Y = X
	goto ag
al:
	aN = base.F64_add(C, aM)
	goto am
M:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dy
	goto c
}
func Fn5632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aR, b, aS, aT, j, k, aU, l, t, aV, d, D, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, E, w, e, F, a5, a6, G, a7, x, a8, a9 int32
	var ba, H, bb, bc, bd, n, u, be, f, I, bf, bg, bh, bi, J, bj int32
	var bk, bl, K, L, bm, bn, o, v, bo, g, N, bp, bq, br, bs, O int32
	var bt, bu, bv, bw, bx, by, bz, p, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL int32
	var c, bM, bN, bO, bP, bQ, bR, bS, bT, bU, P, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, Q, R, S, T, b3, y, U, V, b4, b5, b6, b7, W int64
	var X, b8, Y, b9, ca, Z, aa, h, cb, cc, cd, ce, i, ab, ac, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var cw, ad, cx, cy, cz, cA, cB, cC, ae, af, cD, cE, ag, ah, ai, aj int64
	var cF, z, ak, al, am, an, cG, A, ao, ap, cH, cI, aq, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, ar, cS, cT, cU, cV, cW, as, cX, cY, cZ int64
	var c0, c1, c2, at, au, c3, c4, av, aw, c5, c6, ax, ay, c7, c8, c9 int64
	var da, az, aA, aB, db, aC, dc, B, C, aD, aE, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aF int64
	var aG, aH, aI, dx, dy, dz, dA, dB, dC int64
	var dD, dE, aJ, aK, q, dF, dG, aL, aM, dH, dI, dJ, aN, aO, r, s float64
	var dK, dL, aP, aQ float64
	aR = m.G0
	b = aR - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aS-(b+1216)) < 131073 {
		goto k
	}
	Fn8678(m, b+1216)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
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
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + l1
	dD = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dD
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	Fn10157(m, b+1152, b+864, 316048, 5267040)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bQ
	l = b + 992
	t = b + 848
	aV = m.G0
	d = aV - 48
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if D == 6 {
		goto y
	}
	if D != 33 {
		goto z
	}
	bR = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bS
	Fn8721(m, d+32, d+16)
	a = m.M
	bT = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bU
	Fn8779(m, l, d)
	a = m.M
l:
	m.G0 = d + 48
	P = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(P+-1) {
		goto A
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
y:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	dE = *(*float64)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(dE))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(aY)>>4) & 1)
	goto l
z:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto l
m:
	Fn9120(m, b+1136, 4)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bY
	Fn10157(m, b+1120, b+816, 376, 5267112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b2
	Fn9306(m, b+976, b+800, b+784)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	R = Q + -1
	if 3 < uint64(R) {
		goto b
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	S = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(S) {
		goto C
	}
	T = S
D:
	y = T
o:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	U = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	Fn9895(m, b+1200, b+768, b+752, b+736, 1, b+968)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b7
	Fn10157(m, b+1184, b+720, 135176, 5267184)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = X
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b8
	Y = X & 4294967295
	if Y == 72 {
		goto E
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	Fn9115(m, b+976, b+704)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	Fn10116(m, b+688)
	a = m.M
E:
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	E = base.I32_trunc_sat_f64_u(dF)
	w = j + E
	e = 0
p:
	if Y != 72 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if F <= e {
		goto c
	}
	if uint32(F) <= uint32(e) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a5) <= uint32(e) {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int64)(unsafe.Add(a, uint32(j+a6+e<<3)))
	if h == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
e:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	db = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = db
	if base.I32_wrap_i64(aB) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = base.F64_convert_i32_u(E)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aC
	dc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dc
	Fn9424(m, b+1104, b+240, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
H:
	p = e + 1
f:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	Fn10157(m, b+976, b+224, 139696, 5267256)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	bB = Fn10129(m, b+208, 102208, 10)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = de
	if bB == 0 {
		goto I
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	Fn10157(m, b+1072, b+192, 135424, 5267328)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = di
	Fn10157(m, b+1056, b+176, 183536, 5267400)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	Fn10157(m, b+1040, b+160, 593888, 5267472)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	Fn9870(m, b+976, b+144, b+128, b+112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = p
	goto p
A:
	if P == 0 {
		goto n
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	aZ = Fn10003(m, b+832)
	a = m.M
	if aZ == 0 {
		goto n
	}
	goto m
b:
	y = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto o
B:
	if base.F64_ge(q, float64(0)) == 0 {
		goto J
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto b
	}
J:
	b3 = Fn9997(m, q)
	a = m.M
	y = b3
	goto o
C:
	T = 9221120237041090560
	goto D
d:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aA
	goto e
c:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if ch != 0 {
		goto K
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	Fn9116(m, b+976, b+640)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
L:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cl
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[45]))))
	dI = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = co
	Fn10157(m, b+976, b+624, 316048, 5267832)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	n = b + 920
	u = b + 608
	be = m.G0
	f = be - 48
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if I == 6 {
		goto M
	}
	if I != 33 {
		goto N
	}
	ct = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cu
	Fn8721(m, f+32, f+16)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cw
	Fn8779(m, n, f)
	a = m.M
q:
	m.G0 = f + 48
	ad = *(*int64)(unsafe.Add(a, uint32(b)+928))
	if 1 < uint64(ad+-1) {
		goto O
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+920))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto r
	}
s:
	Fn10017(m, 42, 243456)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	Fn9207(m, b+976, b+672)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ce
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	x = j + base.I32_trunc_sat_f64_u(dG)
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a8) < 3 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(a9) <= 2 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = *(*int64)(unsafe.Add(a, uint32(j+ba)+16))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+944))
	if 1 < uint64(ac+-1) {
		goto Q
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+936))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		p = e
		goto f
	}
	goto c
G:
	if h&4398046511104 != 0 {
		G = b + 976
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
g:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	goto h
P:
	if i&4398046511104 != 0 {
		H = b + 936
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
Q:
	if ac == 0 {
		p = e
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	bb = Fn10003(m, b+656)
	a = m.M
	if bb == 0 {
		p = e
		goto f
	}
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	dJ = *(*float64)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(dJ))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(bh)>>4) & 1)
	goto q
N:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto q
r:
	J = b + 976
	Fn9120(m, J, 4)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cC
	Fn10157(m, J, b+576, 376, 5267904)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = af
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	Fn9306(m, b+976, b+560, b+544)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto i
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto R
	}
	ai = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ai) {
		goto S
	}
	aj = ai
T:
	z = aj
t:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	s = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	al = ak + -1
	if 3 < uint64(al) {
		goto j
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto U
	}
	am = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(am) {
		goto V
	}
	an = am
W:
	A = an
u:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	Fn9895(m, b+1088, b+528, b+512, b+496, 2, b+904)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	K = 0
	L = Fn10106(m, K, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+L))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(L)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aq
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aq
	Fn5620(m, b+976, b+480, b+464, b+448)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cP
	Fn3952(m, b+1008, l1, b+432)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cR
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[47]))))
	dK = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	o = b + 888
	v = b + 416
	bo = m.G0
	g = bo - 48
	m.G0 = g
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if N == 6 {
		goto X
	}
	if N != 33 {
		goto Y
	}
	cT = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cU
	Fn8721(m, g+32, g+16)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = cW
	Fn8779(m, o, g)
	a = m.M
v:
	m.G0 = g + 48
	as = *(*int64)(unsafe.Add(a, uint32(b)+896))
	if 1 < uint64(as+-1) {
		goto Z
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+888))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if ad == 0 {
		goto s
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	bi = Fn10003(m, b+592)
	a = m.M
	if bi == 0 {
		goto s
	}
	goto r
i:
	z = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto t
R:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto i
	}
aa:
	cF = Fn9997(m, r)
	a = m.M
	z = cF
	goto t
S:
	aj = 9221120237041090560
	goto T
j:
	A = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto u
U:
	if base.F64_ge(s, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto j
	}
ab:
	cG = Fn9997(m, s)
	a = m.M
	A = cG
	goto u
V:
	an = 9221120237041090560
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	dL = *(*float64)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_trunc_sat_f64_u(dL))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(br)>>4) & 1)
	goto v
Y:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto v
w:
	O = b + 976
	Fn9120(m, O, 4)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c2
	Fn10157(m, O, b+384, 376, 5269344)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = au
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	Fn9306(m, b+976, b+368, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = -2251799813685248
	av = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	Fn9895(m, b+976, b+336, b+320, b+304, 0, b+880)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ay
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	Fn5620(m, b+976, b+288, b+272, b+256)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 3264
	return
Z:
	if as == 0 {
		goto x
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	bs = Fn10003(m, b+400)
	a = m.M
	if bs == 0 {
		goto x
	}
	goto w
I:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	Fn10157(m, b+976, b+96, 135424, 5267544)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	Fn10157(m, b+976, b+80, 594416, 5267616)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn10157(m, b+976, b+64, 183536, 5267688)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	Fn10157(m, b+1024, b+48, 593888, 5267760)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	Fn9870(m, b+976, b+32, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = p
	goto p
}
func Fn5646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aT, b, aU, aV, e, k, d, F, G, p, u, aW, f, H, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, I, y, g, J, a6, a7, K, a8, z int32
	var a9, ba, bb, L, bc, bd, N, O, q, v, be, h, P, bf, bg, bh int32
	var bi, Q, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, r, bt, bu, bv int32
	var bw, bx, by, bz, bA, R, l, S, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, T, n, U, bL, bM, bN, bO int32
	var c, w, V, bP, bQ, bR, bS, bT, W, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, X, Y, Z, aa, b2, A, ab, ac, ad, b3, B, ae, af, ag, ah int64
	var b4, C, ai, aj, b5, b6, ak, b7, b8, al, am, b9, an, ca, cb, ao int64
	var ap, i, cc, cd, ce, cf, j, aq, ar, cg, ch, ci, cj, ck, as, cl int64
	var cm, cn, co, cp, at, cq, cr, cs, ct, cu, cv, au, av, cw, cx, aw int64
	var ax, cy, cz, ay, x, cA, cB, cC, cD, cE, cF, cG, cH, az, aA, cI int64
	var aB, cJ, D, E, aC, aD, cK, cL, cM, cN, cO, cP, aE, aF, cQ, cR int64
	var aG, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, aH, aI, c9, da, aJ, aK, db, dc, aL, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn int64
	var o, do, dp, aM, aN, s, t, dq, dr, ds, aO, aP, dt, du, dv, aQ float64
	var aR, dw, aS, dx, dy, dz, dA, dB, dC float64
	aT = m.G0
	b = aT - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+1152)) < 131073 {
		goto k
	}
	Fn8678(m, b+1152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn10114(m, l1, 4)
	a = m.M
	d = e + k
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = o
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto v
	}
	Fn10056(m, k)
	a = m.M
v:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	G = e + F
	do = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = do
	V = int64(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bP
	p = b + 944
	u = b + 752
	aW = m.G0
	f = aW - 48
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if H == 6 {
		goto w
	}
	if H != 33 {
		goto x
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bR
	Fn8721(m, f+32, f+16)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bT
	Fn8779(m, p, f)
	a = m.M
l:
	m.G0 = f + 48
	W = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(W+-1) {
		goto y
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto m
	}
n:
	Fn10017(m, 42, 243456)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
w:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*float64)(unsafe.Add(a, uint32(u)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+base.I32_trunc_sat_f64_u(dp))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(aZ)>>4) & 1)
	goto l
x:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto l
m:
	Fn9120(m, b+1104, 4)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	Fn10157(m, b+1088, b+720, 376, 5207424)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	Fn9306(m, b+928, b+704, b+688)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto z
	}
	Z = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(Z) {
		goto A
	}
	aa = Z
B:
	A = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	ab = w + -1
	if 3 < uint64(ab) {
		goto c
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto C
	}
	ac = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ac) {
		goto D
	}
	ad = ac
E:
	B = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = B
	t = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	af = ae + -1
	if 3 < uint64(af) {
		goto d
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto F
	}
	ag = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(ag) {
		goto G
	}
	ah = ag
H:
	C = ah
q:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	Fn9895(m, b+1136, b+672, b+656, b+640, 3, b+904)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dq
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto I
	}
	Fn10056(m, k)
	a = m.M
I:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	Fn10157(m, l0, b+624, 135176, 5207496)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b9
	an = am & 4294967295
	if an == 72 {
		goto J
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cb
	Fn9115(m, b+928, b+608)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	Fn10116(m, b+592)
	a = m.M
J:
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	I = base.I32_trunc_sat_f64_u(dr)
	y = e + I
	g = 0
r:
	if an != 72 {
		goto K
	}
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if J <= g {
		goto e
	}
	if uint32(J) <= uint32(g) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(a6) <= uint32(g) {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+a7+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
g:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	cI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cI
	if base.I32_wrap_i64(aA) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+888)) = base.F64_convert_i32_u(I)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	Fn9424(m, b+1056, b+336, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
M:
	r = g + 1
h:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = D
	Fn10157(m, b+928, b+320, 139696, 5207568)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aC
	bu = Fn10129(m, b+304, 102208, 10)
	a = m.M
	if bu == 0 {
		goto N
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cL
	Fn10157(m, b+1040, b+288, 135424, 5207640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cN
	Fn10157(m, b+1024, b+272, 183536, 5207712)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cP
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aF
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aE
	Fn3492(m, b+992, bx, b+256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn5630(m, b+928, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+928))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	R = 2
	Fn9120(m, b+976, R)
	a = m.M
	dy = *(*float64)(unsafe.Add(a, uint32(b)+976))
	l = e + base.I32_trunc_sat_f64_u(dy)
	dz = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = dz
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(cQ)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = dx
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if S != 0 {
		goto O
	}
	bB = Fn10115(m, 683336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+840)) = base.F64_convert_i32_u(bB)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aG
	cS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	Fn9394(m, b+928, b+240, 2440680, b+224)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
P:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c2
	Fn9876(m, b+928, b+208, b+192, b+176, b+160)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = r
	goto r
y:
	if W == 0 {
		goto n
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
	a0 = Fn10003(m, b+736)
	a = m.M
	if a0 == 0 {
		goto n
	}
	goto m
b:
	A = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto o
z:
	if base.F64_ge(s, float64(0)) == 0 {
		goto Q
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto b
	}
Q:
	b2 = Fn9997(m, s)
	a = m.M
	A = b2
	goto o
A:
	aa = 9221120237041090560
	goto B
c:
	B = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto p
C:
	if base.F64_ge(o, float64(0)) == 0 {
		goto R
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto c
	}
R:
	b3 = Fn9997(m, o)
	a = m.M
	B = b3
	goto p
D:
	ad = 9221120237041090560
	goto E
d:
	C = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto q
F:
	if base.F64_ge(t, float64(0)) == 0 {
		goto S
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto d
	}
S:
	b4 = Fn9997(m, t)
	a = m.M
	C = b4
	goto q
G:
	ah = 9221120237041090560
	goto H
f:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = az
	goto g
e:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ci != 0 {
		goto T
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(dt) == 0 {
		goto U
	}
T:
	Fn10117(m)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ck
	Fn9116(m, b+928, b+544)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
U:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(N)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	O = e + N
	du = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = du
	as = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	q = b + 792
	v = b + 528
	be = m.G0
	h = be - 48
	m.G0 = h
	P = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if P == 6 {
		goto V
	}
	if P != 33 {
		goto W
	}
	cm = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cn
	Fn8721(m, h+32, h+16)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = cp
	Fn8779(m, q, h)
	a = m.M
s:
	m.G0 = h + 48
	at = *(*int64)(unsafe.Add(a, uint32(b)+800))
	if 1 < uint64(at+-1) {
		goto X
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+792))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto t
	}
u:
	Fn10017(m, 42, 243456)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cd
	Fn9207(m, b+928, b+576)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cf
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	z = e + base.I32_trunc_sat_f64_u(ds)
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(a9) < 3 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(ba) <= 2 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bb)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
j:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+880))
	if 1 < uint64(ar+-1) {
		goto Z
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+872))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		r = g
		goto h
	}
	goto e
L:
	if i&4398046511104 != 0 {
		K = b + 928
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
i:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aq
	goto j
Y:
	if j&4398046511104 != 0 {
		L = b + 872
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+872)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
Z:
	if ar == 0 {
		r = g
		goto h
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ch
	bc = Fn10003(m, b+560)
	a = m.M
	if bc == 0 {
		r = g
		goto h
	}
	goto e
V:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	dv = *(*float64)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+base.I32_trunc_sat_f64_u(dv))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[44]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(bh)>>4) & 1)
	goto s
W:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto s
t:
	Q = b + 928
	Fn9120(m, Q, 4)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cv
	Fn10157(m, Q, b+496, 376, 5208000)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = av
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	Fn9306(m, b+928, b+480, b+464)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = -2251799813685248
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ax
	Fn9895(m, b+928, b+448, b+432, b+416, 0, b+784)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = dw
	if uint32(base.I32_wrap_i64(ay)) < 3 {
		goto aa
	}
	Fn10056(m, k)
	a = m.M
aa:
	bm = *(*int32)(unsafe.Add(a, _consts[54]))
	bn = Fn10113(m, bm+8239, k)
	a = m.M
	bo = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(bo)
	aS = base.F64_convert_i32_u(bn)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aS
	Fn10056(m, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = aS
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = x
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cA
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cD
	Fn9870(m, b+928, b+400, b+384, b+368)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cF
	Fn10157(m, b+928, b+352, 626448, 5214696)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	m.G0 = b + 3200
	return
X:
	if at == 0 {
		goto u
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cr
	bi = Fn10003(m, b+512)
	a = m.M
	if bi == 0 {
		goto u
	}
	goto t
N:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c4
	Fn10157(m, b+928, b+144, 135424, 5207784)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	Fn10157(m, b+928, b+128, 594416, 5207856)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	Fn10157(m, b+1008, b+112, 183536, 5207928)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = da
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn3492(m, b+928, bH, b+96)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+928))
	db = *(*int64)(unsafe.Add(a, uint32(b)+936))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn5630(m, b+976, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	T = 2
	Fn9120(m, b+960, T)
	a = m.M
	dB = *(*float64)(unsafe.Add(a, uint32(b)+960))
	n = e + base.I32_trunc_sat_f64_u(dB)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(db)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dA
	dC = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dC
	dc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(dc)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	if U != 0 {
		goto ab
	}
	bL = Fn10115(m, 683368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+808)) = base.F64_convert_i32_u(bL)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	dd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	Fn9394(m, b+928, b+80, 2440752, b+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
ac:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dn
	Fn9876(m, b+928, b+48, b+32, b+16, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	g = r
	goto r
O:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(S)
	goto P
ab:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(U)
	goto ac
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, aA, aB, d, f, e, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, p, j, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, g int32
	var bd, be, q, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw int32
	var c, bx, by, bz, bA, bB, bC, r, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var s, bL, bM, t, u, bN, bO, bP, bQ, bR, bS, v, w, bT, bU, x int64
	var bV, bW, bX, bY, bZ, b0, y, b1, b2, z, A, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, B, ch, ci, C, D, cj, ck int64
	var E, F, G, H, cl, cm, I, cn, co, J, K, cp, cq, k, cr, L int64
	var cs, ct, cu, cv, cw, N, O, cx, cy, P, cz, cA, cB, cC, Q, R int64
	var cD, cE, S, cF, cG, cH, cI, cJ, cK, cL, cM, cN, T, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, U, cX, cY, cZ, c0, c1, c2, c3, c4, V int64
	var c5, c6, c7, c8, W, X, c9, da, Y, Z, db, dc, aa, ab, l, n int64
	var dd, de, df, dg, h, dh, di, dj, dk, ac int64
	var ad, ae, af, ag, ah, ai, aj, ak, o, al, am, an, ao, ap, dl, aq float64
	var ar, as, at, dm, dn, au, av, aw, ax, i, do float64
	ay = m.G0
	b = ay - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(az-(b+1360)) < 131073 {
		goto k
	}
	Fn8678(m, b+1360)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	aB = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 1)
	a = m.M
	e = d + f
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = by
	Fn10157(m, b+1344, b+1008, 104480, 4287264)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bC
	Fn9881(m, b+1232, b+992, b+976)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(r+-1) {
		goto r
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto d
	}
s:
	i = float64(123880)
e:
	bm = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = i
	Fn10056(m, f)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn10157(m, b+3408, b+160, 217480, 4288560)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
	Fn9881(m, b+3408, b+144, b+128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn9551(m, b+3408, b+112)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dc
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[54]))
	bs = Fn10113(m, br+3952, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(bs)
	do = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bt = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(do))+12))
	if bt == bq {
		goto t
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn10157(m, b+3408, b+96, 167048, 4288632)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dg
	Fn9870(m, b+3408, b+80, b+64, b+48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
c:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 3424
	return
a:
	return
d:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bG
	Fn10157(m, b+1328, b+944, 101488, 4287336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bK
	Fn9881(m, b+1216, b+928, b+912)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(s+-1) {
		goto u
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto l
	}
f:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bS
	Fn10157(m, b+3408, b+848, 101584, 4287408)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	Fn9881(m, b+1184, b+832, b+816)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(x+-1) {
		goto v
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto m
	}
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	Fn10157(m, b+3408, b+464, 103928, 4288272)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	Fn9881(m, b+1104, b+448, b+432)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(P+-1) {
		goto w
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto g
	}
x:
	i = float64(431232)
	goto e
r:
	if r == 0 {
		goto d
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bE
	aE = Fn10003(m, b+960)
	a = m.M
	if aE != 0 {
		goto s
	}
	goto d
l:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = t
	u = 4684283197796646912
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = u
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bN
	Fn9900(m, b+3408, b+880, b+864)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	goto f
u:
	if s == 0 {
		goto f
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bM
	aH = Fn10003(m, b+896)
	a = m.M
	if aH == 0 {
		goto f
	}
	goto l
m:
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bY
	Fn10157(m, b+1312, b+784, 214592, 4287480)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	Fn10157(m, b+1296, b+768, 146776, 4287552)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(y+-1) {
		goto y
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto n
	}
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	p = d + aQ
	j = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	o = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto z
	}
	al = float64(0)
	if base.F64_gt(o, al)|base.F64_lt(o, al) != 1 {
		goto b
	}
A:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	Fn10157(m, b+1280, b+688, 214592, 4287624)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if aT != 9 {
		goto B
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	Fn8799(m, b+1264, b+656)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
C:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(B+-1) {
		goto D
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
E:
	C = 4676594587861516288
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = D
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	Fn9900(m, b+3408, b+624, b+608)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	Fn10157(m, b+3408, b+592, 107440, 4287768)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	Fn9881(m, b+1136, b+576, b+560)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(I+-1) {
		goto F
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) != 1 {
		goto b
	}
G:
	J = 4684288695354785792
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = K
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	Fn9900(m, b+3408, b+528, b+512)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cr
	if k == 0 {
		goto p
	}
	if k != 7 {
		goto H
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto p
	}
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	a3 = Fn10113(m, a2+3951, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(a3)
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cu
	Fn9892(m, b+3408, b+496, b+480)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
v:
	if x == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bW
	aL = Fn10003(m, b+800)
	a = m.M
	if aL == 0 {
		goto b
	}
	goto m
n:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = z
	A = 4684283197796646912
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = A
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	Fn9900(m, b+3408, b+736, b+720)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b6
	goto b
y:
	if y == 0 {
		goto o
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	aO = Fn10003(m, b+752)
	a = m.M
	if aO == 0 {
		goto o
	}
	goto n
z:
	if j&255 == 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b8
	aR = Fn10003(m, b+704)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto A
B:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ce
	Fn10157(m, b+3408, b+672, 46288, 4287696)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cg
	goto C
D:
	if B == 0 {
		goto b
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ci
	aW = Fn10003(m, b+640)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto E
F:
	if I == 0 {
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	a0 = Fn10003(m, b+544)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto G
p:
	Fn10017(m, 42, 97192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cC
	Fn10157(m, b+3408, b+400, 99080, 4288344)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
	Fn9881(m, b+1088, b+384, b+368)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(S+-1) {
		goto I
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto h
	}
i:
	i = float64(142488)
	goto e
w:
	if P == 0 {
		goto g
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	a8 = Fn10003(m, b+416)
	a = m.M
	if a8 != 0 {
		goto x
	}
	goto g
q:
	i = float64(123776)
	goto e
h:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	Fn10157(m, b+3408, b+336, 111328, 4288416)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cL
	dm = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dm
	Fn9120(m, b+3408, 2)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cN
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	g = d + base.I32_trunc_sat_f64_u(dn)
	bd = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683242235163049984
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(be)
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if q != 0 {
		goto J
	}
	bf = Fn10115(m, 473280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bf)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cQ
	Fn9394(m, b+3408, b+320, 2290416, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
K:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	Fn9870(m, b+1056, b+288, b+272, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(U+-1) {
		goto L
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto j
	}
	goto q
I:
	if S == 0 {
		goto h
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	bb = Fn10003(m, b+352)
	a = m.M
	if bb != 0 {
		goto i
	}
	goto h
J:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	goto K
j:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c0
	Fn10157(m, b+1248, b+224, 111328, 4288488)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c4
	Fn9881(m, b+1040, b+208, b+192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(V+-1) {
		goto M
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto i
	}
	goto c
L:
	if U == 0 {
		goto j
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	bi = Fn10003(m, b+240)
	a = m.M
	if bi != 0 {
		goto q
	}
	goto j
M:
	if V == 0 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	bl = Fn10003(m, b+176)
	a = m.M
	if bl == 0 {
		goto c
	}
	goto i
t:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dk
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn9190(m, b+3408, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, aJ, aK, aL, aM, aN, aO, C, aP, aQ, aR, aS, aT, D, g, E int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, h, a3, F, G, a4, a5, a6 int64
	var a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, H, bk int64
	var bl, I, J, K, L, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, j, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, N, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var O, e, P, Q, b1, b2, b3, b4, b5, b6, q, r, R, S, b7, b8 int64
	var T, U, b9, ca, cb, cc, cd, V, ce, cf, cg, ch, s, t, W, X int64
	var ci, cj, ck, cl, Y, Z, aa, ab, cm, cn, ac, ad, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, ae int64
	var cz, b, af, ag, d, k, cA, l, u, v, cB, ah, ai, aj, ak, cC int32
	var cD, cE, n, cF, cG, cH, cI, al, cJ, cK, am, o, cL, p, w, cM int32
	var an, ao, ap, cN, aq, cO, cP, ar, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, x, as, c4, at, au, av, c5, y, c6, c7 int32
	var z, c8, A, B, c9, da, db, aw, dc, ax, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, f, dn, ay, do, az, aA, dp, dq int32
	var dr, ds, dt, aB, aC, du, dv, dw, dx, aD, aE, dy, dz, aF, aG, dA float64
	var dB, aH, aI, dC float64
	_ = cG
	c = 0
	cz = m.G0
	b = cz - 1232
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	af = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if af != 0 {
		goto t
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aK
	ag = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if aL == 7 {
		goto u
	}
	k = ag
v:
	if k == 0 {
		l = ag
		goto w
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = cA
w:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[58])))
	if int32(uint32(v)>>16) != l {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	ah = d + cB
	ai = v & 65535
	aj = ai << 3
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	ds = *(*float64)(unsafe.Add(a, uint32(ah+aj+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ds
x:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = C
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aP
	if base.I32_wrap_i64(C) != 72 {
		goto y
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	cD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dt))))
	aC = base.F64_convert_i32_u(cD)
z:
	if base.F64_eq(aC, float64(0)) != 0 {
		goto i
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	cI = *(*int32)(unsafe.Add(a, uint32(d+u)))
	al = d + cI
	du = *(*float64)(unsafe.Add(a, uint32(al)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = du
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	E = int64(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aU
	Fn9881(m, b+1168, b+768, b+752)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aW
	Fn10157(m, b+1152, b+736, 276960, 4404120)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aY
	am = 0
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if aZ == 7 {
		goto A
	}
	o = am
B:
	if o == 0 {
		p = am
		goto C
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = cL
C:
	if p == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[59])))
	if int32(uint32(w)>>16) != p {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	an = d + cM
	ao = w & 65535
	ap = ao << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	dw = *(*float64)(unsafe.Add(a, uint32(an+ap+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dw
D:
	h = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a3
	if h == 0 {
		goto l
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aq = base.I32_trunc_sat_f64_u(dx)
	if h != 7 {
		goto E
	}
	if aq == 0 {
		goto l
	}
E:
	cO = *(*int32)(unsafe.Add(a, _consts[54]))
	cP = Fn10113(m, cO+4461, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(cP)
	ar = base.I32_wrap_i64(h)
	if ar == 81 {
		goto F
	}
	if ar != 72 {
		goto G
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+aq)+12))
	if cQ == 0 {
		goto H
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	Fn10157(m, b+1040, b+560, 97256, 4404336)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn9870(m, b+1072, b+544, b+528, b+512)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
I:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bh
m:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	Fn9870(m, b+928, b+384, b+368, b+352)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	Fn9115(m, b+1008, b+336)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bR
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if c3 != 1 {
		z = 0
		goto J
	}
K:
	x = l1 + 64
L:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = as
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if c4 == as {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bS == 38 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 1
O:
	y = x
P:
	bT = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bU
	c6 = *(*int32)(unsafe.Add(a, _consts[57]))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if c7 == 1 {
		goto L
	}
	z = c6
J:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	Fn9150(m, b+1008, b+320, b+304, z)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	B = A + base.I32_trunc_sat_f64_u(dz)
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(c9) < 3 {
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 2 < uint32(da) {
		goto R
	}
Q:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = O
b:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(Q+-1) {
		goto S
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto n
	}
o:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cu
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cw
	f = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if f == 0 {
		goto c
	}
	dn = 0
	ay = *(*int32)(unsafe.Add(a, _consts[60]))
	if ay == dn {
		goto c
	}
	if uint32(f) < uint32(ay) {
		goto T
	}
	do = *(*int32)(unsafe.Add(a, _consts[61]))
	az = int32(uint32(f) >> 5)
	aA = do + az&134217472 + az&224
	cx = *(*int64)(unsafe.Add(a, uint32(aA)))
	cy = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if cx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(cy^-1) == 0 {
		goto c
	}
T:
	dp = *(*int32)(unsafe.Add(a, _consts[62]))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(dp+int32(uint32(f)>>9)))) = uint8(dq)
c:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
d:
	m.G0 = b + 1232
	return
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
U:
	if base.I32_wrap_i64(D) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		goto j
	}
	goto i
y:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aT
	Fn9872(m, b+1008, b+784)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if D != 1 {
		goto U
	}
	aC = aB
	goto z
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aR
	if af == 1 {
		goto K
	}
	cE = m.G0
	n = cE - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(n))) = 33554836
	cF = *(*int32)(unsafe.Add(a, _consts[63]))
	cG = Fn9991(m, cF, 33554854, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = base.I32_trunc_sat_f64_u(dr)
	goto v
h:
	ak = l1 + 16
	aN = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aO
	Fn9162(m, b+1008, b+800, 513384, 4404048)
	a = m.M
	cC = m.ExcPending
	if cC == 0 {
		goto x
	}
a:
	return
A:
	o = base.I32_trunc_sat_f64_u(dv)
	goto B
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	Fn9162(m, b+1008, b+720, 513384, 4404192)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto D
p:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bH
	goto m
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j
	Fn9106(m, b+1008, b+608, b+592, b+576)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bF
	goto p
l:
	Fn10017(m, 42, 97192)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	Fn10157(m, b+1024, b+448, 97256, 6248760)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bz
	Fn9870(m, b+1088, b+432, b+416, b+400)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto m
F:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	Fn8778(m, b+960, b+704)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(H+-1) {
		goto V
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto q
	}
	goto e
H:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	Fn8733(m, b+1008, b+496, b+480, b+464)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bf
	goto I
q:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = I
	Fn10157(m, b+1008, b+672, 97256, 4404408)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	Fn9870(m, b+1008, b+656, b+640, b+624)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	goto p
V:
	if H == 0 {
		goto e
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	cU = Fn10003(m, b+688)
	a = m.M
	if cU == 0 {
		goto e
	}
	goto q
M:
	c5 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = c5
	goto O
N:
	dy = *(*float64)(unsafe.Add(a, uint32(x)))
	at = base.I32_trunc_sat_f64_u(dy)
	if at != 0 {
		goto W
	}
	au = 2
X:
	*(*int32)(unsafe.Add(a, _consts[57])) = au
	if at != 0 {
		goto Y
	}
	av = l1 + 48
Z:
	y = av
	goto P
W:
	au = 1
	goto X
Y:
	av = x
	goto Z
R:
	db = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = *(*int64)(unsafe.Add(a, uint32(A+db)+16))
	if e == 0 {
		P = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = P
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = P
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		aw = b + 912
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
n:
	if z != 2 {
		goto aa
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto d
S:
	if Q == 0 {
		goto o
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	dc = Fn10003(m, b+288)
	a = m.M
	if dc == 0 {
		goto o
	}
	goto n
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if ax == 81 {
		goto ab
	}
	if ax != 72 {
		goto ac
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	dd = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(dA))+12))
	if dd == 0 {
		goto ad
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn10157(m, b+1008, b+144, 97264, 4404480)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	R = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	Fn9870(m, b+1008, b+128, b+112, b+96)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
ae:
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dB
r:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto d
s:
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dC
	goto r
f:
	ac = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	co = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn9179(m, b+1008, b+176, b+160)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto s
ac:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	Fn10157(m, b+1008, b+48, 97264, 6248832)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	aa = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	Fn9870(m, b+1200, b+32, b+16, b)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto r
ab:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	Fn8778(m, b+864, b+272)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(V+-1) {
		goto af
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto g
	}
	goto f
ad:
	T = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9192(m, b+1008, b+80, b+64)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto ae
g:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	Fn10157(m, b+1008, b+240, 97264, 4404552)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = s
	W = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = s
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	Fn9870(m, b+1008, b+224, b+208, b+192)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto s
af:
	if V == 0 {
		goto f
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	dh = Fn10003(m, b+256)
	a = m.M
	if dh == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn7625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, x, d int32
	var h, aK, i, r, aL, y, z, A, aM, B, aN, aO, aP, aQ, aR, aS int32
	var aT, C, e, j, aU, k, s, aV, D, E, F, aW, G, aX, aY, aZ int32
	var a0, a1, a2, a3, H, f, l, a4, n, t, a5, I, J, K, a6, L int32
	var a7, a8, a9, ba, bb, bc, N, bd, be, bf, bg, bh, O, g, o, bi int32
	var p, u, bj, P, Q, R, bk, S, bl, bm, bn, bo, bp int32
	var c, T, bq, br, U, bs, bt, bu, v, bv, V, bw, bx, W, by, bz int64
	var bA, bB, bC, bD, bE, bF, X, Y, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var Z, aa, ab, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ac, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int64
	var w, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ad, ae, af, cH int64
	var ag, ah, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, q, c0, ai, c1, c2, c3, c4, aj, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, ak, di, al, am, an, ao, dj int64
	var dk, ap, aq, dl, dm, dn, do, dp, dq, dr, ds, dt, du, ar int64
	var dv, dw, as, at, au, dx, dy, dz, dA, dB, dC, av, aw, dD, dE, dF float64
	var dG, dH, dI, dJ, dK float64
	ax = m.G0
	b = ax - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+1184)) < 131073 {
		goto c
	}
	Fn8678(m, b+1184)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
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
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if T == c {
		goto d
	}
	if T != 7 {
		goto o
	}
	dv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(dv) == 0 {
		goto d
	}
o:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	Fn10157(m, b+1152, b+848, 146936, 3467112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bs
	if base.I32_wrap_i64(U) != 72 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(dw))))
	as = base.F64_convert_i32_u(aC)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = as
	au = as
q:
	if base.F64_eq(au, float64(1)) != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
r:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	Fn10157(m, b+3232, b+768, 148520, 3467256)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	aI = Fn10129(m, b+752, 46288, 6)
	a = m.M
	if aI == 0 {
		goto s
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bH
	aJ = Fn10129(m, b+736, 104536, 22)
	a = m.M
	if aJ != 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bJ
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bK == 7 {
		goto t
	}
	h = x
u:
	if h == 0 {
		i = x
		goto v
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aK
v:
	if i == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[64])))
	if int32(uint32(r)>>16) != i {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	y = d + aL
	z = r & 65535
	A = z << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bL
	dy = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = dy
w:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	B = d + l1
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(B)+144)))
	dz = *(*float64)(unsafe.Add(a, uint32(B)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	Fn10157(m, b+1040, b+704, 237128, 3467400)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bQ
	Fn10157(m, b+1008, b+688, 128032, 3467472)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bS
	Fn10157(m, b+992, b+672, 128016, 3467544)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bV
	Fn9876(m, b+3232, b+656, b+640, b+624, b+608)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 3248
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bx
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	Fn9878(m, b+1104, b+816, b+800)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bz
	Fn10157(m, b+1088, b+784, 97528, 3467184)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bB
	goto r
x:
	if base.I32_wrap_i64(v) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(at) != 1 {
		goto f
	}
	goto e
p:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	Fn9872(m, b+3232, b+832)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bv
	at = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if v != 1 {
		goto x
	}
	au = at
	goto q
s:
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b2
	Fn10157(m, b+1120, b+592, 148520, 3467616)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	aS = Fn10129(m, b+576, 148416, 5)
	a = m.M
	if aS == 0 {
		goto y
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	aT = Fn10129(m, b+560, 104624, 24)
	a = m.M
	if aT != 0 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = b8
	C = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 7 {
		goto z
	}
	j = C
A:
	if j == 0 {
		k = C
		goto B
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = aU
B:
	if k == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[65])))
	if int32(uint32(s)>>16) != k {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	D = e + aV
	E = s & 65535
	F = E << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ca
	dB = *(*float64)(unsafe.Add(a, uint32(D+F+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = dB
C:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ce
	G = e + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(G)+144)))
	dC = *(*float64)(unsafe.Add(a, uint32(G)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ac
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cf
	Fn10157(m, b+1024, b+528, 234608, 3467760)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cj
	Fn10157(m, b+992, b+512, 128032, 3467832)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cl
	Fn10157(m, b+976, b+496, 128016, 3467904)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	Fn9876(m, b+3232, b+480, b+464, b+448, b+432)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
t:
	h = base.I32_trunc_sat_f64_u(dx)
	goto u
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bN
	Fn9162(m, b+3232, b+720, 245448, 3467328)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto w
y:
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	Fn10157(m, b+3232, b+416, 139328, 3467976)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = w
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cw
	if 1 < uint64(w+-1) {
		goto D
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto i
	}
	goto b
z:
	j = base.I32_trunc_sat_f64_u(dA)
	goto A
h:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	Fn9162(m, b+3232, b+544, 245448, 3467688)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto C
i:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	a3 = Fn10129(m, b+384, 104536, 22)
	a = m.M
	if a3 != 0 {
		goto E
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cC
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cD == 7 {
		goto F
	}
	l = H
G:
	if l == 0 {
		n = H
		goto H
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+l)+6)))
	n = a4
H:
	if n == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+n<<2&28)+uint32(_consts[66])))
	if int32(uint32(t)>>16) != n {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+l)+12))
	I = f + a5
	J = t & 65535
	K = J << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cE
	dE = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = dE
I:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(l1)
	L = f + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(L)+144)))
	dF = *(*float64)(unsafe.Add(a, uint32(L)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	Fn10157(m, b+1008, b+352, 235368, 3468120)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	Fn9878(m, b+976, b+336, b+320)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cN
	Fn10157(m, b+960, b+304, 128032, 3468192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cP
	Fn10157(m, b+944, b+288, 128016, 3468264)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	Fn9876(m, b+3232, b+272, b+256, b+240, b+224)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
E:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn10157(m, b+3232, b+208, 146424, 3468336)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c0
	if q == 0 {
		goto J
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	N = base.I32_trunc_sat_f64_u(dG)
	if q != 7 {
		goto k
	}
	if N != 0 {
		goto k
	}
J:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ai
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if c5 != aj {
		goto L
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(dH, float64(0)) != 0 {
		goto l
	}
	goto b
D:
	if w == 0 {
		goto b
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	a2 = Fn10003(m, b+400)
	a = m.M
	if a2 == 0 {
		goto b
	}
	goto i
F:
	l = base.I32_trunc_sat_f64_u(dD)
	goto G
j:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cG
	Fn9162(m, b+3232, b+368, 245448, 3468048)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto I
k:
	if base.I32_wrap_i64(q) != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*int32)(unsafe.Add(a, uint32(bd+N)))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(be)
N:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c4
	goto K
M:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	Fn9872(m, b+1056, b+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto N
l:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = db
	O = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto O
	}
	o = O
P:
	if o == 0 {
		p = O
		goto Q
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g+o)+6)))
	p = bi
Q:
	if p == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+p<<2&28)+uint32(_consts[67])))
	if int32(uint32(u)>>16) != p {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g+o)+12))
	P = g + bj
	Q = u & 65535
	R = Q << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = dd
	dJ = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = dJ
n:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(l1)
	S = g + l1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(S)+144)))
	dK = *(*float64)(unsafe.Add(a, uint32(S)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	di = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	Fn10157(m, b+3232, b+128, 235336, 3468480)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = al
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	Fn9878(m, b+3232, b+112, b+96)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn10157(m, b+928, b+80, 128032, 3468552)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	Fn10157(m, b+912, b+64, 128016, 3468624)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	Fn9876(m, b+3232, b+48, b+32, b+16, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
L:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	bg = Fn10149(m, b+176, b+160)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 1 {
		goto b
	}
	goto l
O:
	o = base.I32_trunc_sat_f64_u(dI)
	goto P
m:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = df
	Fn9162(m, b+3232, b+144, 245448, 3468408)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn9372(m *base.Module) int32 {
	b := m.M
	var a6, a, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var x, y, z, A, B, c, bx, by, bz, bA, C, D, E, d, F, bB int64
	var bC, G, H, I, e, J, bD, bE, K, L, N, O, f, bF, bG, P int64
	var Q, R, S, g, bH, bI, T, U, V, W, h, bJ, bK, X, Y, Z int64
	var aa, i, bL, bM, ab, ac, ad, ae, j, bN, bO, af, ag, ah, ai, k int64
	var bP, bQ, aj, ak, al, am, l, bR, bS, an, ao, ap, aq, n, bT, bU int64
	var ar, as, at, au, o, bV, bW, av, aw, ax, ay, p, bX, bY, az, aA int64
	var aB, aC, q, bZ, b0, aD, aE, aF, aG, r, b1, b2, aH, aI, aJ, aK int64
	var s, b3, b4, aL, aM, aN, aO, b5, b6, aP, b7, b8, b9, ca, cb, aQ int64
	var aR, aS, aT, t, cc, cd, aU, aV, aW, aX, u, ce, cf, aY, aZ, a0 int64
	var a1, v, cg, ch, a2, a3, a4, a5, w, ci, cj int64
	a6 = m.G0
	a = a6 - 2448
	m.G0 = a
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = x
	a7 = *(*int32)(unsafe.Add(b, _consts[68]))
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[68])) = 1
	y = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = z
	Fn9295(m, a+2432, a+1376)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = A
	B = 4681235626442358784
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = B
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = by
	bz = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bz
	bA = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bA
	Fn9341(m, a+2368, a+1360, a+1344, a+1328, a+1312, 3)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	C = 4676459347931299840
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = D
	E = 4681236725953986560
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = E
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	F = 4681237275709800448
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bC
	Fn9341(m, a+2368, a+1296, a+1280, a+1264, a+1248, 3)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = 4679219122117017600
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = H
	I = 4681234526930731008
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = I
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e
	J = 4681235076686544896
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bE
	Fn9341(m, a+2368, a+1232, a+1216, a+1200, a+1184, 3)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = 4679220221628645376
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = L
	N = 4681237825465614336
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = O
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = f
	Fn9341(m, a+2368, a+1168, a+1152, a+1136, a+1120, 3)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = 4679222420651900928
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = Q
	R = 4681238375221428224
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = S
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	Fn9341(m, a+2368, a+1104, a+1088, a+1072, a+1056, 3)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = 4679224619675156480
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = U
	V = 4681238924977242112
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = h
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bK
	Fn9341(m, a+2368, a+1040, a+1024, a+1008, a+992, 3)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = 4679226818698412032
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	Z = 4681249920093519872
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bM
	Fn9341(m, a+2368, a+976, a+960, a+944, a+928, 3)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = 4679229017721667584
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ac
	ad = 4681229579128406016
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ae
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bO
	Fn9341(m, a+2368, a+912, a+896, a+880, a+864, 3)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = 4679230117233295360
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ag
	ah = 4681230128884219904
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ai
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bQ
	Fn9341(m, a+2368, a+848, a+832, a+816, a+800, 3)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = 4679231216744923136
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ak
	al = 4681230678640033792
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = am
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = l
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bS
	Fn9341(m, a+2368, a+784, a+768, a+752, a+736, 3)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = 4679232316256550912
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ao
	ap = 4681231228395847680
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aq
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bU
	Fn9341(m, a+2368, a+720, a+704, a+688, a+672, 3)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = 4679233415768178688
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = as
	at = 4681231778151661568
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = au
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bW
	Fn9341(m, a+2368, a+656, a+640, a+624, a+608, 3)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = 4679234515279806464
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aw
	ax = 4681232327907475456
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ay
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bY
	Fn9341(m, a+2368, a+592, a+576, a+560, a+544, 3)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	az = 4679235614791434240
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aA
	aB = 4681232877663289344
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aC
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b0
	Fn9341(m, a+2368, a+528, a+512, a+496, a+480, 3)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = 4679236714303062016
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aE
	aF = 4681233427419103232
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aG
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b2
	Fn9341(m, a+2368, a+464, a+448, a+432, a+416, 3)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aH = 4679237813814689792
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aI
	aJ = 4681233977174917120
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aK
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b4
	Fn9341(m, a+2368, a+400, a+384, a+368, a+352, 3)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aL = 4679127862651912192
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aM
	aN = 4681236176198172672
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aO
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	Fn9136(m, a+2368, a+336, a+320, a+304, 10)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4645322278144311296
	bq = Fn9373(m)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(bq)
	aP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	Fn9136(m, a+2368, a+288, a+272, a+256, 0)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aQ = 4679238913326317568
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	aS = 4681237825465614336
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aT
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cd
	Fn9341(m, a+2368, a+240, a+224, a+208, a+192, 3)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aU = 4679240012837945344
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aV
	aW = 4681238375221428224
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aX
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cf
	Fn9341(m, a+2368, a+176, a+160, a+144, a+128, 3)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aY = 4679240562593759232
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	a0 = 4681238924977242112
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ch
	Fn9341(m, a+2368, a+112, a+96, a+80, a+64, 3)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	a2 = 4679241112349573120
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a3
	a4 = 4681249920093519872
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a5
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cj
	Fn9341(m, a+2368, a+48, a+32, a+16, a, 3)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = a + 2448
	return 87864
a:
	return 0
}
