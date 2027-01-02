package p186

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p185"
	"unsafe"
)

func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aQ, a, aR, aS, f, g, h, l, n, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, o, p, a6, q, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, r, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, s, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var c, t, u, v, bF, w, x, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, y, bQ, bR, z, A, bS, bT, B, C, D, E, F, G, bU, bV int64
	var bW, bX, bY, bZ, H, I, b0, b1, i, J, K, L, N, O, b2, b3 int64
	var b4, b5, j, b6, b7, b8, b9, ca, cb, cc, cd, P, ce, cf, Q, R int64
	var S, T, cg, ch, ci, cj, U, V, W, X, ck, cl, cm, cn, k, co int64
	var cp, cq, cr, cs, ct, Y, Z, aa, ab, ac, ad, cu, cv, ae, cw, cx int64
	var af, cy, cz, cA, cB, ag, cC, cD, ah, ai, aj, ak, al, am, cE, cF int64
	var an, ao, ap, aq, cG, cH, cI, cJ, cK, cL, ar, cM, cN, as, cO, cP int64
	var cQ, cR, cS, cT, cU, at, au, av, aw, ax, ay, az, d, aA, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, aB, aC, c5, c6, c7, c8, aD, aE int64
	var e, aF, aG, aH, aI, c9, da int64
	var db, dc, dd, de, aJ, aK, aL, df, aM, aN, dg, aO, aP float64
	aQ = m.G0
	a = aQ - 3712
	m.G0 = a
	if 33030144 <= uint32(a+1664) {
		goto e
	}
	aR = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(aR-(a+1664)) < 131073 {
		goto e
	}
	Fn8678(m, a+1664)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	g = Fn10114(m, l1, 2)
	b = m.M
	h = f + g
	db = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(h)+8)) = db
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto m
	}
	Fn10056(m, g)
	b = m.M
m:
	dc = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(h)+24)) = dc
	u = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(h)+32)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto n
	}
	Fn10056(m, g)
	b = m.M
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 37
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(l)
	n = f + l
	v = int64(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[1]))))
	dd = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = v
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bF
	Fn10157(m, a+1616, a+1088, 127168, 5617176)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = w
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bL
	Fn9876(m, a+1456, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bN
	Fn10157(m, a+1648, a+1008, 473728, 5617248)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(a)+1656))
	if aW != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 1
	de = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	aX = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(de))))
	aJ = base.F64_convert_i32_u(aX)
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = aJ
	aL = aJ
p:
	if base.F64_ne(aL, float64(0)) != 0 {
		goto b
	}
q:
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aE
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e
	aF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aF
	aG = 4694751441846272000
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = e
	aI = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	Fn9118(m, a+1440, a+64, a+48, a+32, a+16)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a))) = da
	Fn10015(m, a)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	bQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bR
	Fn10157(m, a+1456, a+976, 721928, 5617320)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = z
	bS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bT
	Fn10157(m, a+1456, a+960, 473728, 5617392)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = C
	D = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = D
	E = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = E
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = F
	G = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = B
	Fn8869(m, a+1600, a+944, a+928, a+912)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if a2 == 0 {
		goto r
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bX
	Fn9166(m, a+1584, a+896, 473728, a+880, 5617464, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bZ
	Fn10157(m, a+1456, a+864, 721928, 5617536)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = H
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b1
	Fn10157(m, a+1456, a+848, 473728, 5617608)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = i
	J = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = J
	if i == 0 {
		goto f
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	o = base.I32_trunc_sat_f64_u(df)
	if i != 7 {
		goto s
	}
	if o == 0 {
		goto f
	}
s:
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	a6 = Fn10113(m, p+6324, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(a6)
	q = base.I32_wrap_i64(i)
	if q == 81 {
		goto t
	}
	if q != 72 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(f+o)+12))
	if a7 == 0 {
		goto v
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = K
	Fn10157(m, a+1520, a+688, 97256, 5617680)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = N
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b5
	Fn9870(m, a+1552, a+672, a+656, a+640)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
w:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cb
g:
	r = *(*int32)(unsafe.Add(b, uint32(a)+1576))
	if r == 81 {
		goto x
	}
	if r != 72 {
		goto y
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	bj = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(dg))+12))
	if bj == 0 {
		goto z
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = Y
	Fn10157(m, a+1504, a+384, 97264, 5617824)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ac
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cv
	Fn9870(m, a+1536, a+368, a+352, a+336)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
A:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cz
h:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if cQ&4294967167 != 67 {
		goto B
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cS
C:
	at = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = 4694733849660227584
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = 4694635237211111424
	s = a + 1456
	Fn10143(m, s, 3, a+1152)
	b = m.M
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ax
	ay = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = az
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = d
	aA = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	Fn9511(m, s, a+208, a+192, a+176, a+160)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cW
	bv = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if bv == 0 {
		goto D
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c0
	Fn9166(m, a+1456, a+144, 137896, a+128, 5617968, 1)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c4
	Fn10157(m, a+1456, a+112, 721928, 5618040)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aB
	by = Fn10113(m, p+6325, g)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(by)
	bz = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if bz == 0 {
		goto E
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c8
	Fn9166(m, a+1456, a+96, 244040, a+80, 5618688, 1)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(b, uint32(l0))) = aD
	m.G0 = a + 3712
	return
F:
	if base.I32_wrap_i64(y) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		goto q
	}
	goto b
o:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bP
	Fn9872(m, a+1632, a+992)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	y = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if y != 1 {
		goto F
	}
	aL = aK
	goto p
i:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ct
	goto g
c:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = k
	co = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = k
	Fn9106(m, a+1552, a+736, a+720, a+704)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto i
f:
	Fn10017(m, 42, 97192)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = U
	Fn10157(m, a+1488, a+576, 97256, 6309024)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = W
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cn
	Fn9870(m, a+1568, a+560, a+544, a+528)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto g
t:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cd
	Fn8778(m, a+1312, a+832)
	b = m.M
	P = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(P+-1) {
		goto G
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto j
	}
	goto c
v:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = j
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j
	Fn8733(m, a+1552, a+624, a+608, a+592)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto w
j:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Q
	Fn10157(m, a+1520, a+800, 97256, 5617752)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = S
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cj
	Fn9870(m, a+1552, a+784, a+768, a+752)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
G:
	if P == 0 {
		goto c
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cf
	bb = Fn10003(m, a+816)
	b = m.M
	if bb == 0 {
		goto c
	}
	goto j
k:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cP
	goto h
d:
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ar
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cN
	as = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ar
	Fn9179(m, a+1536, a+416, a+400)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto k
y:
	an = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = an
	Fn10157(m, a+1472, a+288, 97264, 6309096)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ap = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aq
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cJ
	Fn9870(m, a+1456, a+272, a+256, a+240)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cL
	goto h
x:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cB
	Fn8778(m, a+1248, a+512)
	b = m.M
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(ag+-1) {
		goto H
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto l
	}
	goto d
z:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ae
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cx
	af = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ae
	Fn9192(m, a+1536, a+320, a+304)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto A
l:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ah
	Fn10157(m, a+1504, a+480, 97264, 5617896)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = al
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cF
	Fn9870(m, a+1536, a+464, a+448, a+432)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto k
H:
	if ag == 0 {
		goto d
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cD
	bn = Fn10003(m, a+496)
	b = m.M
	if bn == 0 {
		goto d
	}
	goto l
B:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cU
	Fn9072(m, a+1456, a+224)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto C
E:
	Fn10017(m, 42, 96824)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 96824)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, aW, aX, aY, aZ, a0, a1, c, E, F, v, e, G, a2, a3 int32
	var H, a4, w, a5, a6, a7, I, a8, a9, J, n, ba, o, x, bb, K int32
	var L, N, bc, O, P, bd, be, bf, p, q, Q, bg, bh, bi, r, R int32
	var s, bj, t, y, bk, S, T, U, bl, bm, bn, bo, bp, z, bq, V int32
	var f, br, bs, W, bt, bu, X, h, Y, bv, bw, bx, Z, by, A, B int32
	var aa, C, g, ab, bz, bA, ac, bB, bC, bD, bE, ad, bF, bG, bH, bI int32
	var bJ, bK, bL, ae, bM, bN, bO int32
	var d, bP, bQ, bR, bS, af, ag, bT, bU, bV, bW, i, bX, bY, bZ, b0 int64
	var j, ah, ai, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, aj, cg, ch, ci, cj, ck, cl, cm, u, cn, co, ak, cp, cq int64
	var cr, cs, ct, cu, cv, al, am, an, cw, ao, cx, ap, aq, cy, cz, cA int64
	var cB, ar, as, cC, cD, cE, cF, cG, cH, at, cI, cJ, au, av, aw, cK int64
	var cL, cM, ax, cN, cO, cP, cQ, cR, ay, az, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, aA, aB, c3, aC, c4, c5, aD, aE, k, c6, c7 int64
	var c8, l, aF, aG, c9, da, db, dc, dd, de, df, dg, dh, di, dj, aH int64
	var aI, aJ, aK, dk, dl, aL, aM, dm, aN, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, aO, aP, dE, dF, dG, D, dH, dI, dJ, aQ, dK, aR, aS, dL float64
	var dM, dN, dO, dP, dQ, aT, aU float64
	aV = m.G0
	b = aV - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aW-(b+1184)) < 131073 {
		goto n
	}
	Fn8678(m, b+1184)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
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
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
	Fn10157(m, b+1168, b+784, 268120, 6083304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bS
	Fn10157(m, b+1152, b+768, 625464, 6083376)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = af
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1160)))
	if ag == 72 {
		goto q
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bU
	Fn9115(m, b+1136, b+752)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	Fn10116(m, b+736)
	a = m.M
q:
	a1 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	E = c + l1
	F = base.I32_trunc_sat_f64_u(dC)
	v = c + F
	e = a1
r:
	if ag != 72 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G <= e {
		goto c
	}
	if uint32(G) <= uint32(e) {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(a2) <= uint32(e) {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+a3+e<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
e:
	an = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = an
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cw
	if base.I32_wrap_i64(an) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(F)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	cx = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cx
	Fn9424(m, b+1088, b+496, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
u:
	r = e + 1
f:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ap
	R = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l2)))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cy == 7 {
		goto v
	}
	s = R
w:
	if s == 0 {
		t = R
		goto x
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bj
x:
	if t == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+6083448+t<<2&28)))
	if int32(uint32(y)>>16) != t {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	S = c + bk
	T = y & 65535
	U = T << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cz
	dI = *(*float64)(unsafe.Add(a, uint32(S+U+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dI
y:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	Fn10157(m, b+1056, b+464, 592120, 6083520)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cD
	Fn10157(m, b+1040, b+448, 593888, 6083592)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cH
	Fn9900(m, b+1072, b+432, b+416)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	at = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1120)))
	dJ = *(*float64)(unsafe.Add(a, uint32(E)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	Fn10157(m, b+944, b+400, 487464, 6083664)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cJ
	au = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = au
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aw
	aQ = float64(1)
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	if base.I32_trunc_sat_f64_u(dK) != 0 {
		goto z
	}
	aR = float64(0)
A:
	if base.I32_wrap_i64(aw) != 0 {
		goto B
	}
	aS = aR
C:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aS
	z = Fn10106(m, 0, 2)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cL
	Fn10157(m, b+944, b+384, 128032, 6083736)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	V = 3
	Fn9120(m, b+976, V)
	a = m.M
	dM = *(*float64)(unsafe.Add(a, uint32(b)+976))
	f = c + base.I32_trunc_sat_f64_u(dM)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cM)
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(br)
	bs = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dL
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if W != 0 {
		goto D
	}
	bt = Fn10115(m, 892976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bt)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ax
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cP
	Fn9394(m, b+944, b+368, 2610744, b+352)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
E:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	Fn10112(m, z, 0, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+z))) = 1
	X = 4
	Fn9120(m, b+960, X)
	a = m.M
	dN = *(*float64)(unsafe.Add(a, uint32(b)+960))
	h = c + base.I32_trunc_sat_f64_u(dN)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 122161091
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695887099918811136
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ay
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if Y != 0 {
		goto F
	}
	bv = Fn10115(m, 893016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bv)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	cS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	Fn9394(m, b+944, b+320, 2610816, b+304)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	Fn9876(m, b+944, b+288, b+272, b+256, b+240)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aB
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c3
	Z = 0
	aC = aB & 4294967295
	if aC == 72 {
		A = Z
		goto H
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c5
	Fn9115(m, b+944, b+224)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aD
	Fn10116(m, b+208)
	a = m.M
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	A = base.I32_trunc_sat_f64_u(dO)
H:
	B = c + A
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aa = base.I32_trunc_sat_f64_u(dP)
	C = c + aa
	g = Z
I:
	if aC != 72 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if ab <= g {
		goto g
	}
	if uint32(ab) <= uint32(g) {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bz) <= uint32(g) {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bA+g<<3)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = k
i:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	dm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dm
	if base.I32_wrap_i64(aM) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aa)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	dn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	Fn9424(m, b+1008, b+64, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
L:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dp
	ae = g + 1
M:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dt
	Fn10157(m, b+944, b+48, 455248, 6083808)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dx
	Fn10157(m, b+992, b+32, 111736, 6083880)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dB
	Fn9887(m, b+944, b+16, b)
	a = m.M
	bO = m.ExcPending
	if bO == 0 {
		g = ae
		goto I
	}
a:
	return
d:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = am
	goto e
c:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if b3 != 0 {
		goto N
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(dE) == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	Fn9116(m, b+944, b+688)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
O:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b7
	J = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto P
	}
	n = J
Q:
	if n == 0 {
		o = J
		goto R
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ba
R:
	if o == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(x)>>16) != o {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	K = c + bb
	L = x & 65535
	N = L << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b9
	dG = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = dG
S:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cf
	O = 0
	P = Fn10106(m, O, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+P))) = O
	D = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = D
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aj
	cg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ci
	Fn9212(m, b+944, b+656, b+640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	Fn10157(m, b+1120, b+624, 268120, 6084240)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	p = Fn10049(m, bf, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cm
	Fn10109(m, p, Q, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(p)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	cn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	Fn9301(m, b+944, b+592, b+576)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = D
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	Fn9876(m, b+944, b+560, b+544, b+528, b+512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 3232
	return
s:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	Fn9207(m, b+944, b+720)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b0
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	w = c + base.I32_trunc_sat_f64_u(dD)
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(a5) < 3 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a6) <= 2 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+a7)+16))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j
k:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(ai+-1) {
		goto U
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		r = e
		goto f
	}
	goto c
t:
	if i&4398046511104 != 0 {
		H = b + 944
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
j:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ah
	goto k
T:
	if j&4398046511104 != 0 {
		I = b + 912
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
U:
	if ai == 0 {
		r = e
		goto f
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b2
	a8 = Fn10003(m, b+704)
	a = m.M
	if a8 == 0 {
		r = e
		goto f
	}
	goto c
P:
	n = base.I32_trunc_sat_f64_u(dF)
	goto Q
p:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	Fn9162(m, b+944, b+672, 872176, 6084168)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto S
v:
	s = base.I32_trunc_sat_f64_u(dH)
	goto w
o:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	Fn9162(m, b+944, b+480, 245536, 6083448)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto y
z:
	aR = aQ
	goto A
B:
	aS = aQ
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(W)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Y)
	goto G
h:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	goto i
g:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if db != 0 {
		goto V
	}
	if A == 0 {
		goto W
	}
V:
	Fn10117(m)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dd
	Fn9116(m, b+944, b+160)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
W:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = df
	Fn10157(m, b+944, b+144, 455248, 6083952)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	Fn10157(m, b+944, b+128, 268120, 6084024)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	Fn10157(m, b+944, b+112, 111736, 6084096)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aK
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn9887(m, b+944, b+96, b+80)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = r
	goto r
J:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	Fn9207(m, b+944, b+192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bC) < 3 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bD) <= 2 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bE)+16))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = l
m:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aG+-1) {
		goto Y
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto b
	}
	goto g
K:
	if k&4398046511104 != 0 {
		ac = b + 944
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
l:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aF
	goto m
X:
	if l&4398046511104 != 0 {
		ad = b + 848
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dQ
	ae = g
	goto M
Y:
	if aG == 0 {
		goto b
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	bF = Fn10003(m, b+176)
	a = m.M
	if bF != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aB, b, aC, aD, f, h, E, aE, aF, aG, aH, z, aI, aJ, aK, F int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, n, aY, G int32
	var aZ, a0, a1, a2, a3, a4, o, a5, H, a6, a7, a8, a9, ba, I, bb int32
	var J, bc, bd, be, p, bf, K, bg, L, bh, bi, bj, N, A, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, q, bt, O, bu, bv, bw, P, B, bx int32
	var by, i, bz int32
	var c, C, Q, e, bA, bB, R, S, bC, bD, T, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, U, V, bP, bQ, bR, bS, W, bT, bU, X int64
	var bV, bW, Y, Z, aa, bX, bY, bZ, b0, b1, ab, ac, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, r, cg, ch, g, ci, cj int64
	var ck, cl, cm, cn, co, cp, ad, ae, cq, cr, cs, ct, cu, af, cv, cw int64
	var cx, cy, cz, ag, cA, cB, cC, cD, cE, ah, ai, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, s, j, cP, cQ, cR, cS, cT, t, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, aj, c4, ak, al, am, c5, c6, c7, c8 int64
	var c9, da, db, dc, an, dd, ao, ap, aq, de, df, dg, dh, di, dj, ar int64
	var as, dk, dl, dm, u, dn, do, dp, dq, at, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE int64
	var d, dF, dG, dH, dI, au, av, dJ, dK, aw, ax, dL, dM, dN, v, ay float64
	var k, dO, dP, dQ, dR, D, dS, az, dT, dU, dV, dW, w, l, dX, dY float64
	var x, dZ, d0, d1, y, d2, aA float64
	_, _ = aI, aX
	aB = m.G0
	b = aB - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aC-(b+1264)) < 131073 {
		goto j
	}
	Fn8678(m, b+1264)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
j:
	c = 0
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
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4607182418800017408
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = f + l1
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	E = base.I32_wrap_i64(Q)
	e = C
	d = float64(1)
u:
	if E != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	dF = *(*float64)(unsafe.Add(a, uint32(l4)))
	aE = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dF))))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aE)
	z = b + 1216
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	dG = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_add(dG, float64(-1))
w:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = e
	aI = base.B2i32(e != 1)
	if e != 1 {
		goto l
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if bG != 1 {
		goto l
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_lt(d, dH) != 0 {
		goto m
	}
x:
	y = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	u = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if u&-129 != 67 {
		goto y
	}
	q = -32
z:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if bt != base.I32_trunc_sat_f64_u(y) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))) = 0
A:
	O = q + 4
	if O != 0 {
		q = O
		goto z
	}
y:
	bu = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bu != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	d2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	bv = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(d2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bv)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = u
	at = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if u != 1 {
		goto D
	}
	i = base.B2i32(at == 1) & base.F64_eq(y, aA)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_s(i)
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto E
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dC
	Fn10004(m, l0, b+784, b+768)
	a = m.M
c:
	m.G0 = b + 3344
	return
a:
	return
v:
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bB
	Fn9872(m, b+1216, b+960)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if base.I32_wrap_i64(R) != 4 {
		goto F
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bD
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	Fn9070(m, b+1200, 1, b+928, b+912)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
F:
	if R == 1 {
		z = b + 1216
		goto k
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bF
	Fn9067(m, b+3328, b+944)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = b + 3328
	goto k
m:
	if E != 195 {
		goto f
	}
	if e != 1 {
		goto f
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto f
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l4)))
	F = f + base.I32_trunc_sat_f64_u(dI)
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(d, base.F64_convert_i32_s(aL)) == 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(d))+4)))
	av = base.F64_convert_i32_u(aM)
G:
	if base.F64_eq(av, float64(38)) != 0 {
		goto n
	}
d:
	if Q&4294967295 != 195 {
		goto g
	}
	if e != 1 {
		goto g
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto g
	}
	dV = *(*float64)(unsafe.Add(a, uint32(l4)))
	J = f + base.I32_trunc_sat_f64_u(dV)
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(d, base.F64_convert_i32_s(bc)) == 0 {
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(d))+4)))
	w = base.F64_convert_i32_u(bd)
	s = 1
H:
	l = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	j = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if j&-129 != 67 {
		goto I
	}
	p = -32
J:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if bf != base.I32_trunc_sat_f64_u(l) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))) = 0
K:
	K = p + 4
	if K != 0 {
		p = K
		goto J
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = l
	bg = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bg != 195 {
		goto h
	}
	if j != 1 {
		goto h
	}
	if base.F64_ge(l, float64(0)) == 0 {
		goto h
	}
	dX = *(*float64)(unsafe.Add(a, uint32(l5)))
	L = f + base.I32_trunc_sat_f64_u(dX)
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(l, base.F64_convert_i32_s(bh)) == 0 {
		goto h
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(l))+4)))
	x = base.F64_convert_i32_u(bi)
	t = 1
L:
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	if s != 1 {
		goto M
	}
	if t != 1 {
		goto b
	}
	if base.F64_ne(w, x) != 0 {
		goto b
	}
i:
	if base.I32_wrap_i64(e) == 1 {
		ak = e
		goto N
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	Fn9067(m, b+3328, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aj
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c4
	ak = aj & 4294967295
N:
	if base.I32_wrap_i64(ak) != 4 {
		goto O
	}
	al = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	Fn9085(m, b+1024, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c8
	Fn9070(m, b+3328, 0, b+112, b+96)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = da
P:
	if base.I32_wrap_i64(j) == 1 {
		ao = j
		goto Q
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dc
	Fn9067(m, b+3328, b+80)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = an
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dd
	ao = an & 4294967295
Q:
	if base.I32_wrap_i64(ao) != 4 {
		goto R
	}
	ap = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn9085(m, b+992, b+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dh
	Fn9070(m, b+3328, 0, b+48, b+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dj
o:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	e = dm
	d = d1
	goto u
l:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	aJ = Fn10149(m, b+896, b+880)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto x
	}
	goto m
n:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	dJ = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dJ
	if V == 0 {
		goto S
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	Fn9166(m, b+3328, b+720, 304, b+704, 3905592, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	W = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = W
	dK = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dK
	if W != 9 {
		goto T
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bU
	Fn8778(m, b+1088, b+624)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(X+-1) {
		goto U
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto p
	}
q:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cc
	Fn8800(m, b+3328, b+528, b+512)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ce
V:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	r = cf
	v = dN
W:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = r
	if 1 < uint64(r+-1) {
		goto X
	}
	ay = float64(0)
	if base.F64_gt(v, ay)|base.F64_lt(v, ay) != 1 {
		goto d
	}
Y:
	k = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	aX = base.B2i32(g&-129 != 67)
	if g&-129 != 67 {
		goto Z
	}
	n = -32
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if aY != base.I32_trunc_sat_f64_u(k) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = 0
ab:
	G = n + 4
	if G != 0 {
		n = G
		goto aa
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = k
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aZ != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	dO = *(*float64)(unsafe.Add(a, uint32(l5)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(dO))))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(a0)
ad:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if ck != 1 {
		goto r
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if cl != 1 {
		goto r
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ge(dP, dQ) != 0 {
		goto s
	}
ae:
	if g&-129 != 67 {
		goto af
	}
	o = -32
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if a5 != base.I32_trunc_sat_f64_u(k) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))) = 0
ah:
	H = o + 4
	if H != 0 {
		o = H
		goto ag
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = k
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	Fn9885(m, b+1056, b+400, b+384)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 4679239875398991872
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = af
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if cv != af {
		goto ai
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(dR, float64(65535)) == 0 {
		goto t
	}
aj:
	D = float64(2)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = D
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	if g != ag {
		goto al
	}
	ah = 1
	az = base.F64_add(k, D)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = az
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	dT = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	if ai != 9 {
		goto an
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
	Fn9604(m, b+3328, b+288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
ao:
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dU
	goto o
ap:
	if base.I32_wrap_i64(U) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(au) != 38 {
		goto d
	}
	goto n
f:
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bO
	Fn9869(m, b+3328, b+752, b+736)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	U = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if U != 1 {
		goto ap
	}
	av = au
	goto G
S:
	Fn10017(m, 42, 96824)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	Fn10157(m, b+1120, b+688, 97168, 6223488)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	Fn9870(m, b+3328, b+672, b+656, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	r = b8
	v = dM
	goto W
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Fn10157(m, b+3328, b+592, 97168, 3905664)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dL
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b1
	Fn9870(m, b+1168, b+576, b+560, b+544)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto V
U:
	if X == 0 {
		goto q
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	aP = Fn10003(m, b+608)
	a = m.M
	if aP == 0 {
		goto q
	}
	goto p
X:
	if r == 0 {
		goto d
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ch
	aW = Fn10003(m, b+496)
	a = m.M
	if aW == 0 {
		goto d
	}
	goto Y
ac:
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	Fn9872(m, b+1152, b+480)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto ad
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto aq
	}
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cr
	Fn10004(m, l0, b+432, b+416)
	a = m.M
	goto c
r:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cp
	a2 = Fn10149(m, b+464, b+448)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 1 < uint32(a2) {
		goto ae
	}
	goto s
aq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
t:
	D = float64(1)
	goto ak
ai:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cz
	a7 = Fn10149(m, b+368, b+352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 1 {
		goto aj
	}
	goto t
al:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	Fn9559(m, b+3328, b+336, b+320)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	ah = cE
	az = dS
	goto am
an:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cI
	I = 304
	Fn10157(m, b+3328, b+I, I, 3905736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto ao
g:
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cN
	Fn9869(m, b+3328, b+272, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	w = dW
	s = cO
	goto H
h:
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	Fn9869(m, b+3328, b+240, b+224)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	x = dY
	t = cT
	goto L
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto ar
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dl
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
M:
	N = base.I32_wrap_i64(t)
	A = base.I32_wrap_i64(s)
	if A&-129 != 67 {
		goto as
	}
	if N&-129 == 67 {
		goto at
	}
as:
	if A != N {
		goto b
	}
	if A != 4 {
		goto au
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	bk = Fn10146(m, b+208, b+192)
	a = m.M
	if bk != 0 {
		goto b
	}
	goto i
au:
	if base.I32_trunc_sat_f64_u(w) != base.I32_trunc_sat_f64_u(x) {
		goto b
	}
	goto i
at:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c1
	bl = Fn10130(m, b+176, b+160)
	a = m.M
	if bl != 0 {
		goto i
	}
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_add(dZ, float64(1))
	goto P
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_add(d0, float64(1))
	goto o
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
B:
	dn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = do
	Fn9872(m, b+3328, b+864)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dq
	goto C
D:
	P = base.I32_wrap_i64(at)
	B = base.I32_wrap_i64(u)
	if B&-129 != 67 {
		goto av
	}
	if P&-129 == 67 {
		dr = *(*int64)(unsafe.Add(a, uint32(b)+3336))
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(b)+3328))
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(b)+1224))
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = du
		bx = Fn10130(m, b+816, b+800)
		a = m.M
		i = bx
		goto e
	}
av:
	if B != P {
		i = 0
		goto e
	}
	if B == 4 {
		dv = *(*int64)(unsafe.Add(a, uint32(b)+3336))
		*(*int64)(unsafe.Add(a, uint32(b)+856)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(b)+3328))
		*(*int64)(unsafe.Add(a, uint32(b)+848)) = dw
		dx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = dx
		dy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = dy
		by = Fn10146(m, b+848, b+832)
		a = m.M
		i = base.B2i32(by == 0)
		goto e
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(y) == base.I32_trunc_sat_f64_u(aA))
	goto e
E:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	goto c
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, aL, b, C, f, D, aM, aN, aO, aP, E, F, aQ, aR, aS, aT int32
	var aU, G, aV, aW, aX, aY, t, l, aZ, a0, a1, H, e, g, a2, I int32
	var a3, a4, n, a5, J, a6, a7, a8, h, o, K, a9, ba, L, N, bb int32
	var bc, O, u, v, i, P, bd, be, Q, bf, R, bg, S, T, d, U int32
	var V, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, W, bs, p, bt int32
	var X, bu, bv, bw, w, bx, by, x, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, Y, Z, y, aa, ab, bJ, z, bK, bL int32
	var c, bM, bN, A, bO, bP, bQ, bR, bS, ac, ad, ae, af, ag, ah, bT int64
	var bU, ai, bV, bW, bX, bY, bZ, b0, b1, aj, ak, al, am, an, b2, b3 int64
	var b4, b5, b6, b7, b8, j, ao, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, ap, cj, ck, cl, cm, cn, co, cp, aq, cq, cr, cs, ar, ct, as int64
	var at, q, cu, cv, cw, cx, cy, cz, cA, cB, k, cC, cD, cE, au, cF int64
	var av, aw, cG, cH, cI, cJ, ax, cK, ay, cL, cM, cN, r, cO, cP, cQ int64
	var cR, cS, cT, az, aA, cU, cV, cW, cX, aB, aC, cY, cZ, aD, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, aE, aF, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, aG, aH, dj, dk, dl, dm, dn, do, dp int64
	var aI, aJ, dq, dr, ds, dt, du, dv, dw, s, aK, dx, dy, dz, dA, dB float64
	_, _, _, _, _, _ = ba, bc, bd, bj, bl, bn
	B = 0
	aL = m.G0
	b = aL - 3568
	m.G0 = b
	C = -1
	f = B
	D = B
o:
	if C == 1 {
		d = f
		U = D
		goto f
	}
	if 33030144 <= uint32(b+1488) {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aM-(b+1488)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	Fn8678(m, b+1488)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bN
	Fn10157(m, b+1456, b+840, 262352, 3660720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = A
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bO
	if 1 < uint64(A+-1) {
		goto p
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	Fn9880(m, b+1472, b+808)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aS != 2 {
		goto q
	}
	dq = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dq) == 0 {
		goto i
	}
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if aT != 72 {
		goto r
	}
	aU = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aV = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(dr))+12))
	if aV == aU {
		goto s
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	Fn10157(m, b+1408, b+728, 111680, 3660792)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	ah = 4689071570935611392
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = af
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	Fn9870(m, b+1440, b+712, b+696, b+680)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
t:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	H = 6
	Fn9120(m, b+1136, H)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b8
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	g = e + base.I32_trunc_sat_f64_u(dt)
	a2 = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(g)+18)) = -1023278590
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 4684027286465282048
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if I != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	a3 = Fn10115(m, 316568)
	a = m.M
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ao
	Fn9394(m, b+1104, b+632, 2227200, b+616)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
v:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ch
	Fn9120(m, b+1392, 2)
	a = m.M
	du = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	n = e + base.I32_trunc_sat_f64_u(du)
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dv
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ci)
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a5)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if J != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	a6 = Fn10115(m, 316632)
	a = m.M
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ap
	Fn9394(m, b+1072, b+600, 2227272, b+584)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	h = Fn10049(m, a8, 72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	o = e + h
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cn
	Fn10109(m, h, K, b+568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	co = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
	Fn10109(m, h, 1, b+552)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(h)
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	Fn9309(m, l3, b+536, b+520)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 0
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[13])) = N
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	if L < bb {
		R = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = e
	bc = 0
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	if O <= u {
		P = u
		goto y
	}
	v = u
z:
	if v != 0 {
		goto A
	}
	i = 8
B:
	if i < O {
		v = i
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	P = i
y:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = Fn8674(m, be, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[15])) = Q
	if Q != 0 {
		goto C
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto D
c:
	goto E
a:
	bI = int32(m.ExcTag)
	dp = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bI == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
f:
	if U != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(l1)
	V = d + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(V)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ar
	dw = *(*float64)(unsafe.Add(a, uint32(V)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	Fn10157(m, b+1424, b+72, 244040, 3660864)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = at
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bk + -1
	m.G0 = b + 3568
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	E = 0
	F = Fn10106(m, E, 2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aQ+F))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(F)
	goto h
p:
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bQ
	aP = Fn10003(m, b+824)
	a = m.M
	if aP != 0 {
		goto h
	}
	goto b
r:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	Fn10157(m, b+1184, b+792, 111680, 6211032)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = al
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ds
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = am
	an = 4689071570935611392
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = al
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	Fn9870(m, b+1168, b+776, b+760, b+744)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b6
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	t = Fn10049(m, aY, 72)
	a = m.M
	l = G + t
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = -536561674044560
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(t)
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	Fn9301(m, b+1216, b+664, b+648)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bZ
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(I)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(J)
	goto x
j:
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	S = bg + R*164 + -164
	T = b + 860
	if T == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	d = e
	U = 0
	goto f
C:
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	R = bf
	goto j
A:
	i = v << 1
	goto B
I:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bm + -1
	cy = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cy
	bn = 8
	cz = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	cA = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cB
	Fn10157(m, b+1024, b+504, 128032, 3660936)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cC
	s = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3544)) = s
	if 1 < uint64(k+-1) {
		goto J
	}
	aK = float64(0)
	if base.F64_gt(s, aK)|base.F64_lt(s, aK) == 1 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	Fn10015(m, b+88)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cF
	if base.I32_wrap_i64(au) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
J:
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	bp = Fn10003(m, b+488)
	a = m.M
	if bp == 0 {
		goto d
	}
	goto k
K:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = av
	aw = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	Fn8916(m, b+1008, b+472, b+456, 1841185875, 3661008)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cJ
	W = d + l1
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(W)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ax
	dx = *(*float64)(unsafe.Add(a, uint32(W)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ax
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cK
	Fn10157(m, b+1344, b+440, 315992, 6211104)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	Fn9120(m, b+1328, 2)
	a = m.M
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	p = d + base.I32_trunc_sat_f64_u(dy)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = s
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bt)
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if X != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	bu = Fn10115(m, 904560)
	a = m.M
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bu)
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	Fn9394(m, b+960, b+424, 3661080, b+408)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
M:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	Fn9876(m, b+1312, b+392, b+376, b+360, b+344)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if w < 6 {
		goto e
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dz) == 0) != 0 {
		goto e
	}
	if w|128 == 195 {
		goto e
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	Fn9293(m, b+1296, b+328, b+312)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
N:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aB
	aC = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cZ
	Fn9233(m, b+1280, b+296, b+280)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	x = base.I32_wrap_i64(aD)
	if x == 58 {
		goto l
	}
	if x == 195 {
		goto l
	}
	if x != 67 {
		goto O
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c3
	Fn9281(m, b+1264, b+264, b+248)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bB != 58 {
		goto P
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aE
	aF = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aE
	db = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	Fn9241(m, b+1248, b+168, b+152, 1841185875, b+136, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
Q:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = di
	bE = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if bE != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
L:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(X)
	goto M
e:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cX
	goto N
O:
	if aD != 1 {
		goto S
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if c4 == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
		dA = *(*float64)(unsafe.Add(a, uint32(b)+1392))
		dB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
		*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_add(dA, dB)
		goto m
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c8
	Fn9558(m, b+1264, b+232, b+216)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	Fn9166(m, b+1248, b+200, 392, b+184, 3661152, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto Q
R:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aG
	aH = 4689183721121644544
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = d
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	Fn9166(m, b+880, b+120, 125304, b+104, 3661224, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dm
	goto d
F:
	Y = int32(dp)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 860
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ab == 0 {
		goto n
	}
	if aa == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if bJ == aa {
		goto T
	}
	z = 0
U:
	if z != 0 {
		bK = *(*int32)(unsafe.Add(a, uint32(b)+3564))
		C = z
		f = bK
		D = Z
		goto o
	}
	Fn66(m, y, Z)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	z = ab
	goto U
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, Y, Z, aa, f, e, ab, h, d, ac, n, i, ad, o, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var p, q, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX int32
	var aY, aZ, a0, s, a1, a2, a3, t, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd int32
	var c, be, bf, u, bg, bh, bi, v, w, bj, bk, bl, bm, bn, bo, bp int64
	var bq, x, br, bs, bt, bu, bv, y, bw, bx, by, bz, bA, z, bB, bC int64
	var bD, bE, bF, A, bG, bH, bI, bJ, bK, B, bL, bM, bN, bO, bP, C int64
	var bQ, bR, bS, bT, bU, D, bV, bW, bX, bY, bZ, E, b0, b1, b2, b3 int64
	var b4, F, b5, b6, b7, b8, b9, G, ca, cb, cc, cd, ce, H, cf, cg int64
	var ch, ci, cj, I, ck, cl, cm, cn, co, J, cp, cq, cr, cs, ct, K int64
	var cu, cv, cw, cx, cy, L, j, cz, N, cA, cB, k, cC, cD, cE, l int64
	var cF, cG, cH, O, cI, cJ, P, cK, cL, Q, cM, cN, R, cO, cP, S int64
	var cQ, cR, T, cS, cT, U, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, g, V, W int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz float64
	_ = aa
	X = m.G0
	b = X - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(Y-(b+1312)) < 131073 {
		goto b
	}
	Fn8678(m, b+1312)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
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
	aa = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn10114(m, l1, 11)
	a = m.M
	ab = Fn10113(m, f+3628, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + h
	ac = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = base.F64_convert_i32_u(ab)
	Fn10056(m, e)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bf
	n = 2
	Fn9120(m, b+1280, n)
	a = m.M
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	i = h + base.I32_trunc_sat_f64_u(dm)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ad)
	o = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if o != 0 {
		goto d
	}
	ae = Fn10115(m, 461488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ae)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bi
	Fn9394(m, b+1008, b+912, 2273640, b+896)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = w
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bm
	Fn9304(m, b+1008, b+880, b+864, b+848)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn10113(m, f+3622, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		goto f
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	Fn9166(m, b+1296, b+832, 453696, b+816, 4142832, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = x
	dn = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dn
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	Fn9166(m, b+1008, b+800, 461784, b+784, 4145208, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bv
	al = Fn10113(m, f+3612, 0)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(al)
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = y
	Fn9166(m, b+1008, b+768, 457320, b+752, 4145568, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bA
	an = Fn10113(m, f+3613, e)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(an)
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	Fn9166(m, b+1008, b+736, 457368, b+720, 4146000, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bF
	ap = Fn10113(m, f+3617, 0)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ap)
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	Fn9166(m, b+1008, b+704, 461856, b+688, 4146504, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bK
	ar = Fn10113(m, f+3614, 0)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(ar)
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	Fn9166(m, b+1008, b+672, 461888, b+656, 4147080, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bP
	at = Fn10113(m, f+3630, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(at)
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	Fn9166(m, b+1008, b+640, 461912, b+624, 4149600, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bU
	av = Fn10113(m, f+3632, 0)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(av)
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	Fn9166(m, b+1008, b+608, 462008, b+592, 4150824, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bZ
	ax = Fn10113(m, f+3611, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(ax)
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	Fn9166(m, b+1008, b+576, 456088, b+560, 4150968, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b4
	az = Fn10113(m, f+3615, e)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(az)
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	Fn9166(m, b+1008, b+544, 456192, b+528, 4151328, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b9
	aB = Fn10113(m, f+3608, 0)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aB)
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = G
	Fn9166(m, b+1008, b+512, 434016, b+496, 4151616, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ce
	aD = Fn10113(m, f+3606, e)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aD)
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	Fn9166(m, b+1008, b+480, 217848, b+464, 4151760, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cj
	aF = Fn10113(m, f+3616, e)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(aF)
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	Fn9166(m, b+1008, b+448, 462056, b+432, 4154280, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = co
	aH = Fn10113(m, f+3627, e)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aH)
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	Fn9166(m, b+1008, b+416, 317072, b+400, 4154424, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ct
	aJ = Fn10113(m, f+3618, 0)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aJ)
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = K
	Fn9166(m, b+1008, b+384, 462152, b+368, 4154568, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(p)
	q = h + p
	L = int64(*(*uint8)(unsafe.Add(a, uint32(q)+576)))
	do = *(*float64)(unsafe.Add(a, uint32(q)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = do
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	Fn9881(m, b+1040, b+352, b+336)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if N == 0 {
		goto c
	}
	if N != 7 {
		goto g
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(dp) == 0 {
		goto c
	}
g:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	Fn10157(m, b+1008, b+320, 126616, 4154640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = k
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cC
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = dq
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cE
	Fn10157(m, b+1008, b+304, 128408, 4154712)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cF
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = dr
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cH
	Fn10157(m, b+1008, b+288, 98624, 4154784)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ds
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	Fn10157(m, b+1008, b+272, 101728, 4154856)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	P = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = dt
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	Fn10157(m, b+1008, b+256, 104176, 4154928)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = du
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	Fn10157(m, b+1008, b+240, 105560, 4155000)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	R = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = dv
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cP
	Fn10157(m, b+1008, b+224, 107440, 4155072)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = dw
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cR
	Fn10157(m, b+1008, b+208, 217768, 4155144)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	T = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dx
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
	Fn10157(m, b+1008, b+192, 217848, 4155216)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	U = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = dy
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cV
	r = 0
	aV = Fn10113(m, f+3607, r)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aW == r {
		goto q
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	Fn9166(m, b+1008, b+176, 206712, b+160, 4155360, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	Fn10157(m, b+1008, b+144, 206712, 4155432)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c5
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aZ == 0 {
		goto r
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c9
	Fn9166(m, b+1008, b+128, 217584, b+112, 4155504, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = db
	s = 0
	a1 = Fn10113(m, f+3609, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if a2 == s {
		goto s
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	Fn9166(m, b+1008, b+96, 461800, b+80, 4155576, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dh
	t = 0
	a4 = Fn10113(m, f+3610, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if a5 == t {
		goto t
	}
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	Fn9166(m, b+1008, b+64, 462184, b+48, 4155720, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	Fn9405(m, b+1008, b+32, b+16, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	V = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = dz
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 3360
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(o)
	goto e
t:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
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
	Fn10017(m, 42, 96824)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bx, b, by, bz, L, c, d, g, bA, h, z, bB, N, O, P, bC int32
	var bD, Q, i, bE, j, A, bF, R, S, T, bG, bH, U, k, bI, l int32
	var B, bJ, V, W, X, bK, bL, Y, n, bM, o, C, bN, Z, aa, ab int32
	var bO, bP, f, bQ, ac, bR, ad, bS, bT, bU, bV, bW, bX, ae, af, ag int32
	var ah, ai, bY, bZ, aj, b0, b1, b2, b3, b4, b5, ak, b6, b7, al, p int32
	var b8, q, D, b9, am, an, ao, ca, cb, ap, r, cc, s, E, cd, aq int32
	var ar, as, ce, cf, cg, at, t, ch, u, F, ci, au, av, aw, cj, ck int32
	var cl, cm, ax, v, cn, w, G, co, ay, az, aA, cp, cq, cr, cs, ct int32
	var e, aB, cu, cv, cw, aC, aD, cx, cy, aE, cz, cA, cB, aF, cC, aG int64
	var aH, cD, cE, cF, cG, aI, cH, cI, cJ, aJ, aK, cK, cL, aL, cM, cN int64
	var cO, aM, aN, cP, cQ, H, cR, aO, cS, cT, cU, cV, aP, aQ, cW, cX int64
	var I, aR, cY, cZ, aS, c0, c1, aT, c2, c3, c4, c5, c6, aU, aV, aW int64
	var c7, c8, c9, da, db, dc, aX, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, J, dn, do, aY, aZ, dp, dq, dr, ds, a0, a1, dt, du, dv, x int64
	var dw, dx, dy, dz, dA, dB, a2, dC, dD, dE, a3, dF, dG, dH, dI, dJ int64
	var dK, dL, a4, dM, dN, dO, a5, a6, dP, dQ, a7, dR, dS, a8, dT, dU int64
	var dV, a9, ba, dW, dX, bb, bc, bd, dY, be, dZ, d0, bf, d1, d2, d3 int64
	var bg, bh, d4, d5 int64
	var bi, d6, bj, d7, bk, d8, bl, d9, ea, eb, ec, bm, ed, K, ee, bn float64
	var bo, ef, y, bp, eg, bq, eh, br, bs, bt, ei, ej, bu, bv, bw, ek float64
	bx = m.G0
	b = bx - 3056
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(by-(b+976)) < 131073 {
		goto e
	}
	Fn8678(m, b+976)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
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
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	bi = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bi
	if aB == 7 {
		goto t
	}
	g = L
u:
	if g == 0 {
		h = L
		goto v
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bA
v:
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(z)>>16) != h {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + bB
	O = z & 65535
	P = O << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cu
	d6 = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d6
w:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aC
	Fn10157(m, b+912, b+704, 263416, 3220152)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cy
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aE
	bj = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bj
	Q = 0
	if aE == 7 {
		goto x
	}
	i = Q
y:
	if i == 0 {
		j = Q
		goto z
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bE
z:
	if j == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[21])))
	if int32(uint32(A)>>16) != j {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	R = c + bF
	S = A & 65535
	T = S << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cz
	d7 = *(*float64)(unsafe.Add(a, uint32(R+T+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d7
A:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aF
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cC
	if base.I32_wrap_i64(aF) == 0 {
		goto B
	}
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aG
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aH
	cD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aH
	Fn9166(m, b+3040, b+672, 263416, b+656, 3220296, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	bk = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bk
	U = 0
	if aI == 7 {
		goto C
	}
	k = U
D:
	if k == 0 {
		l = U
		goto E
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bI
E:
	if l == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[22])))
	if int32(uint32(B)>>16) != l {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + bJ
	W = B & 65535
	X = W << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cH
	d8 = *(*float64)(unsafe.Add(a, uint32(V+X+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d8
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cL
	Fn9881(m, l0, b+624, b+608)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aL
	bl = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bl
	Y = 0
	if aL == 7 {
		goto G
	}
	n = Y
H:
	if n == 0 {
		o = Y
		goto I
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bM
I:
	if o == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[23])))
	if int32(uint32(C)>>16) != o {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + bN
	aa = C & 65535
	ab = aa << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cM
	d9 = *(*float64)(unsafe.Add(a, uint32(Z+ab+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = d9
J:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	cP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	Fn9881(m, b+896, b+576, b+560)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	cR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cR
	aO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aO
	f = base.I32_wrap_i64(aO)
	if uint32(f+-80) < 12 {
		goto j
	}
	if f == 195 {
		goto j
	}
	if f != 72 {
		goto K
	}
j:
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cT
	aS = H
L:
	if f != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	eb = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eb))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bT)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aT
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if c2 != aT {
		goto O
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_le(ec, float64(0)) != 0 {
		goto k
	}
P:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aW
	Fn9878(m, b+3040, b+448, b+432)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	ae = 1
Q:
	db = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dc
	af = 0
	aX = aS
	ag = af
	ah = af
	ai = ae
R:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bY == 0 {
		goto S
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	Fn9166(m, b+3040, b+416, 127912, b+400, 3220512, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	bm = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bm
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ed = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = base.I64_extend_i32_u(aj) & 255
	if ah == 0 {
		goto T
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dk
	Fn9207(m, b+3040, b+304)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dm
	ak = ag
U:
	if aj&255 == 0 {
		goto V
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	Fn9166(m, b+3040, b+288, 135528, b+272, 3220584, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if (base.B2i32(aX != 0)|ak)&1 == 0 {
		goto W
	}
	Fn10117(m)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dB
	Fn9116(m, b+3040, b+256)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
W:
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a2
	bp = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bp
	al = 0
	if a2 == 7 {
		goto X
	}
	p = al
Y:
	if p == 0 {
		q = al
		goto Z
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b8
Z:
	if q == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[24])))
	if int32(uint32(D)>>16) != q {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	am = c + b9
	an = D & 65535
	ao = an << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dC
	eg = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = eg
aa:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a3
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dF
	if base.I32_wrap_i64(a3) == 0 {
		goto ab
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	Fn9166(m, b+3040, b+224, 263416, b+208, 3220728, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dL
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a4
	bq = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bq
	ap = 0
	if a4 == 7 {
		goto ac
	}
	r = ap
ad:
	if r == 0 {
		s = ap
		goto ae
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cc
ae:
	if s == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[25])))
	if int32(uint32(E)>>16) != s {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aq = c + cd
	ar = E & 65535
	as = ar << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dM
	eh = *(*float64)(unsafe.Add(a, uint32(aq+as+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = eh
af:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	dP = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dQ
	Fn9881(m, b+768, b+176, b+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(a7+-1) {
		goto ag
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto n
	}
b:
	ej = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ej
	bb = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	dY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	Fn9906(m, b+752, b+80, b+64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(be+-1) {
		goto ah
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		goto c
	}
o:
	m.G0 = b + 3056
	return
a:
	return
t:
	g = base.I32_trunc_sat_f64_u(bi)
	goto u
f:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cw
	Fn9162(m, b+3040, b+720, 245536, 3220080)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto w
x:
	i = base.I32_trunc_sat_f64_u(bj)
	goto y
g:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cB
	Fn9162(m, b+3040, b+688, 245536, 3220224)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto A
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = base.I32_trunc_sat_f64_u(bk)
	goto D
h:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cJ
	Fn9162(m, b+3040, b+640, 244960, 3220368)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto F
G:
	n = base.I32_trunc_sat_f64_u(bl)
	goto H
i:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cO
	Fn9162(m, b+3040, b+592, 277120, 3220440)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cV
	Fn9115(m, b+3040, b+544)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	Fn10116(m, b+528)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cX
	ea = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ac = base.I32_trunc_sat_f64_u(ea)
	I = *(*int64)(unsafe.Add(a, uint32(b)+920))
	aR = I & 4294967295
	if aR != 0 {
		goto ai
	}
	if ac == 0 {
		aS = I
		goto L
	}
ai:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cZ
	Fn9207(m, b+848, b+512)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ad = 1
	aX = I
	ag = base.B2i32(aR == 0) | base.B2i32(ac != 0)
	ah = ad
	ai = ad
	goto R
M:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	Fn9872(m, b+832, b+496)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto N
k:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aU
	ae = 0
	goto Q
O:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c6
	bV = Fn10149(m, b+480, b+464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 1 < uint32(bV) {
		goto P
	}
	goto k
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn10017(m, 42, 96824)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	K = float64(0)
	J = 0
	if ai == 0 {
		y = K
		x = J
		goto d
	}
	if f != 72 {
		goto aj
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+880))
	b1 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ee))))
	bo = base.F64_convert_i32_u(b1)
ak:
	if base.F64_le(bo, float64(1)) == 0 {
		goto p
	}
	y = K
	x = J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = y
	ak = 0
	goto U
p:
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a1
	dt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	Fn9878(m, b+3040, b+336, b+320)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	y = ef
	x = dv
	goto d
al:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	b3 = Fn10149(m, b+368, b+352)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if uint32(b3) < 2 {
		y = K
		x = J
		goto d
	}
	goto p
aj:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	Fn9872(m, b+3040, b+384)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = bn
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aZ
	if aY != aZ {
		goto al
	}
	bo = bn
	goto ak
X:
	p = base.I32_trunc_sat_f64_u(bp)
	goto Y
l:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dE
	Fn9162(m, b+3040, b+240, 245536, 3220656)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aa
ac:
	r = base.I32_trunc_sat_f64_u(bq)
	goto ad
m:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	Fn9162(m, b+3040, b+192, 267952, 3220800)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto af
n:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bm
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	bt = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bt
	at = 0
	if a8 == 7 {
		goto am
	}
	t = at
an:
	if t == 0 {
		u = at
		goto ao
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ch
ao:
	if u == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[26])))
	if int32(uint32(F)>>16) != u {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	au = c + ci
	av = F & 65535
	aw = av << 3
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = dT
	ei = *(*float64)(unsafe.Add(a, uint32(au+aw+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ei
ap:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	dW = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	Fn9881(m, b+3040, b+112, b+96)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ag:
	if a7 == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dS
	cg = Fn10003(m, b+144)
	a = m.M
	if cg == 0 {
		goto b
	}
	goto n
am:
	t = base.I32_trunc_sat_f64_u(bt)
	goto an
q:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	Fn9162(m, b+3040, b+128, 227976, 3220872)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto ap
c:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	bw = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bw
	ax = 0
	if bf == 7 {
		goto aq
	}
	v = ax
ar:
	if v == 0 {
		w = ax
		goto as
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cn
as:
	if w == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[27])))
	if int32(uint32(G)>>16) != w {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ay = c + co
	az = G & 65535
	aA = az << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d1
	ek = *(*float64)(unsafe.Add(a, uint32(ay+aA+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ek
s:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5
	Fn9881(m, b+3040, b+16, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto o
ah:
	if be == 0 {
		goto c
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d0
	cm = Fn10003(m, b+48)
	a = m.M
	if cm != 0 {
		goto o
	}
	goto c
aq:
	v = base.I32_trunc_sat_f64_u(bw)
	goto ar
r:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d3
	Fn9162(m, b+3040, b+32, 227976, 3220944)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, aR, aS, e, u, g, d, v, i, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, w int32
	var x, y, f, be, z, bf, bg, A, h, bh, bi, bj, bk, bl, bm, bn int32
	var bo, B, j, bp, bq, br, bs, bt, bu, bv, k, l, C, D, bw, bx int32
	var by int32
	var c, E, F, G, H, I, n, bz, bA, bB, bC, J, bD, bE, bF, bG int64
	var bH, bI, bJ, K, L, bK, bL, bM, bN, bO, bP, bQ, q, r, bR, bS int64
	var N, bT, bU, bV, bW, bX, O, bY, P, Q, R, bZ, b0, S, b1, T int64
	var U, V, W, X, Y, b2, b3, b4, b5, b6, b7, Z, b8, aa, ab, ac int64
	var b9, ad, ae, ca, cb, af, cc, cd, ce, ag, ah, s, ai, aj, o, cf int64
	var cg, ch, ci, cj, ak, ck, cl, cm, al, cn, co, am, an, ao, ap, aq int64
	var cp, cq, cr, cs, ct, ar, as, at, au, av, cu, cv, cw, cx, cy, cz int64
	var cA, aw, ax, ay, cB, cC, cD, cE, az, cF, cG, aA, aB, p, cH, cI int64
	var cJ, cK, aC, aD, cL, cM, aE, cN, cO, cP, cQ, cR, cS, cT, cU, aF int64
	var cV, cW, cX, cY, cZ, aG, c0, c1, c2, c3, c4, aH int64
	var c5, c6, c7, aI, c8, c9, da, db, dc, dd, aJ, aK, de, df, dg, dh float64
	var aL, di, dj, dk, t, dl, dm, aM, aN, dn, do, dp, dq, aO, aP, dr float64
	var ds, dt, du, dv, dw float64
	aQ = m.G0
	b = aQ - 3536
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aR-(b+1472)) < 131073 {
		goto d
	}
	Fn8678(m, b+1472)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	u = 3
	g = Fn10114(m, l1, u)
	a = m.M
	d = e + g
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = c5
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(u) {
		goto k
	}
	Fn10056(m, g)
	a = m.M
k:
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c6
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto l
	}
	Fn10056(m, g)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	i = e + v
	G = int64(*(*uint8)(unsafe.Add(a, uint32(i)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = G
	H = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = H
	c7 = *(*float64)(unsafe.Add(a, uint32(i)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = c7
	aI = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aI
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))))
	c8 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = n
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	Fn9876(m, b+1360, b+1008, b+992, b+976, b+960)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	c9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = J
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bD
	Fn10157(m, b+1328, b+944, 183536, 6130032)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bF
	Fn10157(m, b+1312, b+928, 593888, 6130104)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bJ
	Fn9900(m, b+1440, b+912, b+896)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = da
	K = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto m
	}
	Fn10056(m, g)
	a = m.M
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = L
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bK
	if base.I32_wrap_i64(L) != 0 {
		goto n
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	if base.I32_trunc_sat_f64_u(db) == 0 {
		goto e
	}
n:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bM
	Fn10157(m, b+1408, b+880, 268120, 6130176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	Fn10157(m, b+1392, b+864, 3152, 6130248)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if aZ != 7 {
		goto o
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(dc) == 0 {
		goto e
	}
o:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bQ
	Fn10157(m, b+3520, b+848, 268120, 6130320)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	Fn10157(m, b+1376, b+832, 128592, 6130392)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bS
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = Fn10113(m, a2+8228, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(a3)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	Fn9870(m, b+3520, b+816, b+800, b+784)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	dd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dd
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bY
	Fn10157(m, b+3520, b+768, 183536, 6131328)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = P
	Fn5795(m, b+3520, b+752)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if 1 < uint64(R+-1) {
		goto p
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto f
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = e + A
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))))
	dk = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dk
	t = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ah
	s = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = s
	dl = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = t
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))))
	dm = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aj
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	Fn9933(m, b+3520, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ak
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ck
	if base.I32_wrap_i64(ak) != 6 {
		goto q
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cm
	Fn8778(m, b+1056, b+416)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(al+-1) {
		goto r
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto g
	}
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ax
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dp = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aw
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	Fn9870(m, b+3520, b+304, b+288, b+272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
s:
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cE
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dq
t:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(az+-1) {
		goto u
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto i
	}
b:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	m.G0 = b + 3536
	return
a:
	return
f:
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	de = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	Fn10157(m, b+3520, b+720, 430584, 6131400)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	Fn9940(m, b+1456, b+704, b+688)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if X == 0 {
		goto v
	}
	if X != 7 {
		goto j
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(df) != 0 {
		goto j
	}
v:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Y
w:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b7
	bb = Fn10129(m, b+656, 266856, 7)
	a = m.M
	if bb == 0 {
		goto c
	}
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b8
	Fn10157(m, b+3520, b+640, 183536, 6131544)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aa
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b9
	Fn10157(m, b+3520, b+624, 593160, 6131616)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ad
	w = 0
	x = Fn10106(m, w, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+x))) = w
	y = 3
	Fn9120(m, b+1296, y)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	f = e + base.I32_trunc_sat_f64_u(aL)
	di = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = di
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ca)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dj
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cb)
	be = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(be)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(x)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if z != 0 {
		goto x
	}
	bf = Fn10115(m, 896976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(bf)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = af
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	Fn9394(m, b+3520, b+608, 2615136, b+592)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
y:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aL
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto c
	}
	Fn10056(m, g)
	a = m.M
	goto c
p:
	if R == 0 {
		goto c
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	a7 = Fn10003(m, b+736)
	a = m.M
	if a7 == 0 {
		goto c
	}
	goto f
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	Fn10157(m, b+1344, b+672, 111688, 6131472)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b5
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(z)
	goto y
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	Fn10157(m, b+1248, b+496, 96720, 6325440)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = au
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	do = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = av
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = au
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	Fn9876(m, b+3520, b+480, b+464, b+448, b+432)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cA
	goto t
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	Fn10157(m, b+1280, b+384, 96720, 6131688)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ap
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn9876(m, b+3520, b+368, b+352, b+336, b+320)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto s
r:
	if al == 0 {
		goto h
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = co
	bi = Fn10003(m, b+400)
	a = m.M
	if bi == 0 {
		goto h
	}
	goto g
i:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + B
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(j)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	dr = *(*float64)(unsafe.Add(a, uint32(j)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dr
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(B)
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aB
	ds = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ds
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	Fn9876(m, b+3520, b+240, b+224, b+208, b+192)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	Fn10157(m, b+1232, b+176, 3152, 6131760)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if br != 72 {
		goto z
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bs = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(dt))+12))
	if bs == 0 {
		goto A
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	Fn10157(m, b+1168, b+96, 111680, 6131832)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	du = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn9870(m, b+1200, b+80, b+64, b+48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
u:
	if az == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cG
	bo = Fn10003(m, b+256)
	a = m.M
	if bo == 0 {
		goto b
	}
	goto i
z:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	Fn10157(m, b+1152, b+160, 111680, 6325512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dw
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aG
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c4
	Fn9870(m, b+1216, b+144, b+128, b+112)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
A:
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cS
	dv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dv
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	k = Fn10049(m, bv, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	Fn10109(m, k, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(k)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	Fn9301(m, b+1200, b+C, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, b, aB, aC, e, c, aD, i, f, aE, aF, aG, A, aH, aI, aJ int32
	var aK, B, C, aL, aM, D, aN, aO, aP, E, F, aQ, aR, aS, G, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, a5, a6, a7, j int32
	var k, H, a8, a9, ba, I, g, bb, bc, J, bd, be, bf, K, bg, bh int32
	var bi, bj, l, n, L, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, p int32
	var bu, bv, bw, bx, by int32
	var d, N, bz, O, bA, bB, P, Q, bC, bD, bE, bF, bG, R, bH, bI int64
	var S, T, bJ, bK, U, V, bL, bM, W, X, bN, bO, Y, Z, bP, aa int64
	var ab, bQ, bR, ac, q, bS, bT, r, bU, ad, bV, bW, ae, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, af, ag, s, t, b5, b6, b7, b8, b9, ca, ah int64
	var cb, cc, cd, ce, cf, ai, aj, ak, al, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, u, am, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, an, ao, cD, cE, v, w, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var ap, cN, cO, cP, cQ, cR, cS, cT, aq, ar, as, at, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, x, c2, c3, au, av, aw, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, ax, de, df, ay int64
	var dg, h, dh, di, dj, dk, dl, y, dm, dn, do, dp, dq, dr, ds, az float64
	var dt, z, du, dv, dw float64
	aA = m.G0
	b = aA - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aB-(b+1248)) < 131073 {
		goto g
	}
	Fn8678(m, b+1248)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	dg = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = N
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bz
	Fn10157(m, b+1200, b+896, 97528, 4490376)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(l1)
	i = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if i|128 != 195 {
		goto b
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	f = e + base.I32_trunc_sat_f64_u(dh)
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	switch aE + -4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 6:
		goto o
	}
b:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	dk = *(*float64)(unsafe.Add(a, uint32(c)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = h
	if aW != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(dk) != 0 {
		goto h
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(c)+600)) = dl
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(c)+608)) = uint8(ac)
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
c:
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1240)))
	if an != 7 {
		goto p
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto f
	}
p:
	K = base.I32_wrap_i64(an)
	if uint32(K&-5) < 3 {
		goto f
	}
	if K&-129 == 67 {
		goto f
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ao
	az = *(*float64)(unsafe.Add(a, uint32(c)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = az
	if ao != 72 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(az))+12))
	if bg == 0 {
		goto r
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	Fn10157(m, b+992, b+224, 111680, 4490664)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cI
	Fn9870(m, b+992, b+208, b+192, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cK
s:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cT
t:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	Fn8719(m, b+992, b+112)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(dt, float64(0)) != 0 {
		goto u
	}
	bo = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150827794137088
d:
	Fn10056(m, l1)
	a = m.M
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 3296
	return
a:
	return
v:
	Fn9120(m, b+1136, 2)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bR
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = h
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	dj = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bP
	Fn10157(m, b+992, b+752, 3152, 4490520)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	goto b
w:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	Y = 4693146704625532928
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = X
	aU = Fn10130(m, b+848, b+832)
	a = m.M
	if aU == 0 {
		goto b
	}
	goto e
m:
	if i != 195 {
		goto x
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	G = aR
y:
	if G != 115 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = V
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bM
	W = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	aT = Fn10130(m, b+880, b+864)
	a = m.M
	if aT != 0 {
		goto e
	}
	goto b
n:
	if i != 195 {
		goto z
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	E = aO
A:
	F = E & 65535
	if F == 110 {
		goto w
	}
	if F != 98 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	U = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	aQ = Fn10130(m, b+816, b+800)
	a = m.M
	if aQ != 0 {
		goto e
	}
	goto b
l:
	if i != 195 {
		goto B
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	D = aL
C:
	if D != 110 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = R
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	S = 4648066659167240192
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	aN = Fn10130(m, b+784, b+768)
	a = m.M
	if aN != 0 {
		goto e
	}
	goto b
o:
	if i != 195 {
		goto D
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	A = aF
E:
	if A != 112 {
		goto b
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bB
	P = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	aH = Fn10130(m, b+736, b+720)
	a = m.M
	if aH == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = h
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	di = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bC
	Fn10157(m, b+1152, b+704, 3152, 4490448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	aJ = Fn10129(m, b+688, 245920, 1)
	a = m.M
	if aJ != 0 {
		goto v
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bG
	aK = Fn10129(m, b+672, 25624, 1)
	a = m.M
	if aK == 0 {
		goto b
	}
	B = 0
	C = Fn10106(m, B, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+C))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(C)
	goto b
D:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	A = aG
	goto E
B:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	D = aM
	goto C
z:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	E = aP
	goto A
x:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	G = aS
	goto y
h:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	y = *(*float64)(unsafe.Add(a, uint32(c)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = y
	if q != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	aX = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(y))))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aX)
	o = b + 1136
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	dm = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(dm, float64(-1))
G:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b2
	Fn9878(m, b+1120, b+592, b+576)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b4
	Fn8719(m, b+992, b+560)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(dn, float64(0)) != 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if a3 != 72 {
		goto I
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	a4 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(do))+12))
	if a4 == 0 {
		goto J
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	Fn10157(m, b+992, b+400, 111680, 4490592)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	Fn9870(m, b+1184, b+384, b+368, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
K:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cf
	goto c
F:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	Fn9872(m, b+992, b+656)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = r
	bU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bU
	if base.I32_wrap_i64(r) != 4 {
		goto L
	}
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	ae = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	Fn9070(m, b+1104, 1, b+624, b+608)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto G
L:
	if r == 1 {
		o = b + 1136
		goto i
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bY
	Fn9067(m, b+992, b+640)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	o = b + 992
	goto i
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cn
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = h
	co = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	dp = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dp
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = co
	I = 4
	Fn9120(m, b+992, I)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	g = e + base.I32_trunc_sat_f64_u(dq)
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dr
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ct)
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bb)
	bc = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(bc)
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = u
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if J != 0 {
		goto M
	}
	bd = Fn10115(m, 571152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bd)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cw
	Fn9394(m, b+992, b+544, 2334840, b+528)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
N:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cC
	Fn9304(m, b+992, b+512, b+496, b+480)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ai
	Fn10157(m, b+992, b+464, 111680, 6255672)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	Fn9870(m, b+992, b+448, b+432, b+416)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cl
	goto c
J:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	j = Fn10049(m, a7, 72)
	a = m.M
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	H = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ca
	Fn10109(m, j, H, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(j)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ah
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cd
	Fn9301(m, b+1184, b+320, b+304)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto K
M:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(J)
	goto N
f:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = x
	z = *(*float64)(unsafe.Add(a, uint32(c)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = z
	if x != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	bq = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(z))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bq)
	p = b + 1168
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	du = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_add(du, float64(-1))
P:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dd
	Fn9878(m, b+1088, b+32, b+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if ax == 0 {
		goto Q
	}
	if ax != 7 {
		goto k
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto k
	}
Q:
	bv = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4683535255011852288
	goto d
q:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	Fn10157(m, b+992, b+288, 111680, 6255744)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	Fn9870(m, b+992, b+272, b+256, b+240)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	goto t
r:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	l = Fn10049(m, bj, 72)
	a = m.M
	n = e + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	Fn10109(m, l, L, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(l)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cP
	Fn9301(m, b+992, b+144, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cR
	goto s
u:
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150003160416256
	goto d
O:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	Fn9872(m, b+1168, b+96)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if base.I32_wrap_i64(au) != 4 {
		goto R
	}
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn9070(m, b+992, 1, b+64, b+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c7
	goto P
R:
	if au == 1 {
		p = b + 1168
		goto j
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	Fn9067(m, b+992, b+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	p = b + 992
	goto j
k:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = df
	Fn8719(m, b+992, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(dw, float64(0)) == 0 {
		bx = 195
		*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(bx)
		*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693151033952567296
		goto d
	}
	by = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150621635706880
	goto d
}
func Fn6750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bh, b, bi, bj, U, c, f, bk, g, B, bl, V, W, X, bm, bn int32
	var Y, h, bo, i, C, bp, Z, aa, ab, bq, br, ac, j, bs, k, D int32
	var bt, ad, ae, af, bu, bv, ag, E, bw, bx, by, bz, bA, bB, ah, l int32
	var bC, n, F, bD, ai, aj, ak, bE, bF, bG, al, e, bH, o, G, bI int32
	var am, an, ao, ap, bJ, bK, bL, aq, p, bM, q, H, bN, ar, as, at int32
	var bO, au, r, bP, s, I, bQ, av, aw, ax, bR, bS, bT, bU, ay, t int32
	var bV, u, J, bW, az, aA, aB, bX, bY, aC, v, bZ, w, K, b0, aD int32
	var aE, aF, b1, b2, b3, aG, x, b4, y, L, b5, aH, aI, aJ, b6, aK int32
	var b7, b8, b9, aL, z, ca, A, N, cb, aM, aN, aO, cc, cd int32
	var d, ce, cf, cg, ch, aP, aQ, ci, cj, ck, cl, cm, cn, aR, aS, co int64
	var cp, cq, cr, cs, ct, O, cu, aT, cv, cw, cx, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var aU, aV, cT, aW, cU, cV, cW, cX, cY, cZ, aX, aY, c0, c1, aZ, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, a0, a1, da, db, dc, dd, de, df, a2 int64
	var a3, dg, dh, di, dj, a4, a5, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, P, Q, a6, a7, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, a8, a9, R, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, ba, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, S, T, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, bb, bc, ei, ej, ek, el, bd, be, em, en float64
	var eo, ep, eq, er, es, et, bf, bg, eu, ev, ew, ex, ey float64
	bh = m.G0
	b = bh - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bi-(b+1040)) < 131073 {
		goto e
	}
	Fn8678(m, b+1040)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	U = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto v
	}
	f = U
w:
	if f == 0 {
		g = U
		goto x
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bk
x:
	if g == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(B)>>16) != g {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	V = c + bl
	W = B & 65535
	X = W << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cf
	ed = *(*float64)(unsafe.Add(a, uint32(V+X+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ed
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	Fn9881(m, b+1024, b+784, b+768)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Y = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto z
	}
	h = Y
A:
	if h == 0 {
		i = Y
		goto B
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bo
B:
	if i == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(C)>>16) != i {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	Z = c + bp
	aa = C & 65535
	ab = aa << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cl
	ef = *(*float64)(unsafe.Add(a, uint32(Z+ab+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ef
C:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aR
	Fn10157(m, b+992, b+736, 128016, 3335064)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cp
	ac = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto D
	}
	j = ac
E:
	if j == 0 {
		k = ac
		goto F
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bs
F:
	if k == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[42])))
	if int32(uint32(D)>>16) != k {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ad = c + bt
	ae = D & 65535
	af = ae << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cr
	eh = *(*float64)(unsafe.Add(a, uint32(ad+af+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = eh
G:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cu
	bb = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if aT != 1 {
		goto H
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	Fn9907(m, b+3088, b+576)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if O != 1 {
		goto b
	}
	if base.F64_eq(bb, bc) != 0 {
		goto c
	}
b:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	aY = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aY
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	Fn9906(m, b+864, b+496, b+480)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(aZ+-1) {
		goto I
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+864))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto i
	}
j:
	aL = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d4 == 7 {
		goto J
	}
	z = aL
K:
	if z == 0 {
		A = aL
		goto L
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = ca
L:
	if A == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[43])))
	if int32(uint32(N)>>16) != A {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aM = c + cb
	aN = N & 65535
	aO = aN << 3
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d5
	ey = *(*float64)(unsafe.Add(a, uint32(aM+aO+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ey
l:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
M:
	m.G0 = b + 3104
	return
a:
	return
v:
	f = base.I32_trunc_sat_f64_u(ec)
	goto w
f:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ch
	Fn9162(m, b+3088, b+800, 244960, 3334920)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto y
z:
	h = base.I32_trunc_sat_f64_u(ee)
	goto A
g:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cn
	Fn9162(m, b+3088, b+752, 245536, 3334992)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto C
D:
	j = base.I32_trunc_sat_f64_u(eg)
	goto E
h:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	Fn9162(m, b+3088, b+720, 262248, 3335136)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto G
N:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cO
	ah = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto O
	}
	l = ah
P:
	if l == 0 {
		n = ah
		goto Q
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bC
Q:
	if n == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[44])))
	if int32(uint32(F)>>16) != n {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ai = c + bD
	aj = F & 65535
	ak = aj << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cQ
	ej = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ej
R:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	Fn10157(m, b+976, b+544, 128016, 3335280)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bG == 0 {
		goto N
	}
	al = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto S
	}
	e = al
T:
	if e == 0 {
		o = al
		goto U
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	o = bH
U:
	if o == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[45])))
	if int32(uint32(G)>>16) != o {
		goto n
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	bI = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	am = c + bI
	an = G & 65535
	ao = 3
	ap = an << (uint(ao) % 32)
	el = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(am+ap+G&65528)+8)) = el
	*(*uint8)(unsafe.Add(a, uint32(am+an+ap&524224))) = uint8(aW)
	if uint32(base.I32_wrap_i64(aW)) < uint32(ao) {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cZ
	goto b
H:
	ag = base.I32_wrap_i64(O)
	E = base.I32_wrap_i64(aT)
	if E&-129 != 67 {
		goto V
	}
	if ag&-129 == 67 {
		goto W
	}
V:
	if E == ag {
		goto X
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cy
	Fn9907(m, b+3088, b+704)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
W:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	bA = Fn10130(m, b+624, b+608)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	Fn9907(m, b+3088, b+592)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto b
	}
	goto c
X:
	if E != 4 {
		goto Y
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cC
	bx = Fn10146(m, b+672, b+656)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cE
	Fn9907(m, b+3088, b+640)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto c
	}
	goto b
Y:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	Fn9907(m, b+3088, b+688)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(bb) == base.I32_trunc_sat_f64_u(bc) {
		goto c
	}
	goto b
O:
	l = base.I32_trunc_sat_f64_u(ei)
	goto P
m:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cS
	Fn9162(m, b+3088, b+560, 245536, 3335208)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto R
S:
	e = base.I32_trunc_sat_f64_u(ek)
	goto T
n:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cX
	Fn9166(m, b+3088, b+528, 262248, b+512, 3335352, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto o
i:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c5
	aq = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c6 == 7 {
		goto Z
	}
	p = aq
aa:
	if p == 0 {
		q = aq
		goto ab
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bM
ab:
	if q == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[46])))
	if int32(uint32(H)>>16) != q {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + bN
	as = H & 65535
	at = as << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c7
	en = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = en
ac:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a0
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = db
	au = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto ad
	}
	r = au
ae:
	if r == 0 {
		s = au
		goto af
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bP
af:
	if s == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[47])))
	if int32(uint32(I)>>16) != s {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + bQ
	aw = I & 65535
	ax = aw << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dd
	ep = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ep
ag:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	Fn9870(m, b+912, b+416, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a4
	a5 = 4683245533697933312
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a5
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	Fn9876(m, b+944, b+368, b+352, b+336, b+320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	Fn9907(m, b+3088, b+304)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dt
	ay = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if du == 7 {
		goto ah
	}
	t = ay
ai:
	if t == 0 {
		u = ay
		goto aj
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bV
aj:
	if u == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[48])))
	if int32(uint32(J)>>16) != u {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	az = c + bW
	aA = J & 65535
	aB = aA << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dv
	er = *(*float64)(unsafe.Add(a, uint32(az+aB+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = er
ak:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Q
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a6
	a7 = 4684376381407100928
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn9933(m, b+896, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aC = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto al
	}
	v = aC
am:
	if v == 0 {
		w = aC
		goto an
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bZ
an:
	if w == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[49])))
	if int32(uint32(K)>>16) != w {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aD = c + b0
	aE = K & 65535
	aF = aE << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dF
	et = *(*float64)(unsafe.Add(a, uint32(aD+aF+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = et
ao:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	Fn10157(m, b+3088, b+176, 261536, 3335712)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = R
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dI
	if 1 < uint64(R+-1) {
		goto ap
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto d
	}
t:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	goto M
I:
	if aZ == 0 {
		goto j
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c3
	bL = Fn10003(m, b+464)
	a = m.M
	if bL == 0 {
		goto j
	}
	goto i
Z:
	p = base.I32_trunc_sat_f64_u(em)
	goto aa
p:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	Fn9162(m, b+3088, b+448, 278256, 3335424)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ac
ad:
	r = base.I32_trunc_sat_f64_u(eo)
	goto ae
q:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = df
	Fn9162(m, b+3088, b+432, 244376, 3335496)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ag
ah:
	t = base.I32_trunc_sat_f64_u(eq)
	goto ai
r:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dx
	Fn9162(m, b+3088, b+288, 291696, 3335568)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ak
al:
	v = base.I32_trunc_sat_f64_u(es)
	goto am
s:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	Fn9162(m, b+3088, b+192, 268120, 3335640)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ao
d:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dM
	aG = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto aq
	}
	x = aG
ar:
	if x == 0 {
		y = aG
		goto as
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = b4
as:
	if y == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[50])))
	if int32(uint32(L)>>16) != y {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aH = c + b5
	aI = L & 65535
	aJ = aI << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dO
	ev = *(*float64)(unsafe.Add(a, uint32(aH+aJ+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ev
at:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dS
	aK = c + l1
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+144)))
	ew = *(*float64)(unsafe.Add(a, uint32(aK)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	dT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	Fn10157(m, b+880, b+128, 237672, 3335856)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dW
	Fn9876(m, b+3088, b+112, b+96, b+80, b+64)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto t
ap:
	if R == 0 {
		goto d
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	b3 = Fn10003(m, b+160)
	a = m.M
	if b3 != 0 {
		goto t
	}
	goto d
aq:
	x = base.I32_trunc_sat_f64_u(eu)
	goto ar
u:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dQ
	Fn9162(m, b+3088, b+144, 245448, 3335784)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto at
J:
	z = base.I32_trunc_sat_f64_u(ex)
	goto K
k:
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	Fn9162(m, b+3088, b+48, 291936, 3335928)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var br, a, bs, bt, bu, bv, bw, bx, J, K, L, by, N, O, P, Q int32
	var bz, R, S, T, bA, bB, bC, U, V, W, bD, bE, X, Y, Z, bF int32
	var bG, bH, bI, aa, ab, ac, bJ, bK, ad, ae, af, bL, bM, ag, ah, ai int32
	var bN, bO, aj, ak, al, bP, am, bQ, bR, bS, bT, bU, bV, bW, an, ao int32
	var ap int32
	var c, bX, bY, bZ, b0, b1, b2, p, q, aq, ar, b3, b4, b5, b6, b7 int64
	var b8, d, r, b9, ca, cb, cc, as, at, cd, ce, au, av, cf, cg, ch int64
	var ci, cj, ck, aw, cl, cm, ax, cn, co, cp, cq, ay, az, cr, cs, aA int64
	var aB, ct, cu, aC, cv, cw, aD, aE, cx, cy, cz, cA, aF, aG, cB, cC int64
	var cD, cE, cF, cG, aH, aI, cH, cI, cJ, cK, cL, cM, aJ, cN, cO, cP int64
	var aK, aL, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var aM, aN, c4, c5, aO, aP, c6, c7, c8, c9, da, db int64
	var dc, e, aQ, s, aR, aS, aT, f, aU, t, aV, g, aW, u, aX, aY float64
	var aZ, a0, dd, h, a1, v, a2, a3, w, a4, de, i, a5, x, a6, a7 float64
	var a8, df, j, a9, y, ba, bb, z, bc, dg, k, bd, A, be, B, C float64
	var bf, dh, l, bg, D, bh, bi, E, bj, di, n, bk, F, bl, bm, bn float64
	var dj, dk, G, dl, o, bo, H, bp, bq, I float64
	br = m.G0
	a = br - 3072
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto c
	}
	bs = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(bs-(a+1024)) < 131073 {
		goto c
	}
	Fn8678(m, a+1024)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	bX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bY
	Fn10157(m, a+992, a+720, 289520, 3275520)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = b2
	Fn9900(m, a+1008, a+704, a+688)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	q = p & 4294967295
	if q != 4 {
		goto g
	}
	aq = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aq
	ar = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ar
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ar
	Fn9070(m, a+928, 6, a+656, a+640)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b6
	dc = *(*float64)(unsafe.Add(b, uint32(a)+992))
	aT = dc
h:
	d = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	r = d & 4294967295
	if base.F64_gt(aT, float64(0)) == 0 {
		goto i
	}
	if r == 4 {
		goto j
	}
	if d == 1 {
		N = l5
		goto k
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ca
	Fn9067(m, a+928, a+128)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	N = a + 928
k:
	f = *(*float64)(unsafe.Add(b, uint32(N)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	Q = P & 256
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(Q)
	if Q == 0 {
		goto d
	}
	if d == 1 {
		R = l5
		goto n
	}
	cb = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cc
	Fn9067(m, a+928, a+112)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	R = a + 928
n:
	g = *(*float64)(unsafe.Add(b, uint32(R)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
p:
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	aY = base.F64_convert_i32_u(T & 512)
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = aY
	G = aY
q:
	if q != 4 {
		goto r
	}
	aO = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aO
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aP
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c7
	*(*int64)(unsafe.Add(b, uint32(a))) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aP
	Fn9070(m, a+928, 6, a+16, a)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c9
	dl = *(*float64)(unsafe.Add(b, uint32(a)+960))
	bq = dl
s:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	I = float64(0)
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(base.F64_gt(G, I) | base.F64_lt(G, I) ^ base.F64_gt(bq, I))
b:
	m.G0 = a + 3072
	return
a:
	return
g:
	if p == 1 {
		J = a + 1008
		goto t
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = b8
	Fn9067(m, a+928, a+672)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	J = a + 928
t:
	e = *(*float64)(unsafe.Add(b, uint32(J)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	aS = base.F64_convert_i32_u(L & 2)
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = aS
	aT = aS
	goto h
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		K = 0
		goto w
	}
	aQ = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aQ)), e)
	if base.F64_lt(s, float64(0)) != 0 {
		goto x
	}
	aR = s
y:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
w:
	L = K
	goto v
x:
	aR = base.F64_add(s, aQ)
	goto y
z:
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aM
	aN = 4647714815446351872
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aN
	c4 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aM
	Fn9070(m, a+960, 6, a+64, a+48)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+960))
	G = dk
	goto q
i:
	if r != 4 {
		goto A
	}
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = au
	av = 4638707616191610880
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = av
	cf = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cg = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cf
	Fn9070(m, a+928, 6, a+608, a+592)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ci
	dd = *(*float64)(unsafe.Add(b, uint32(a)+992))
	w = dd
B:
	a4 = float64(0)
	if base.F64_gt(w, a4)|base.F64_lt(w, a4) != 1 {
		goto e
	}
	if q != 4 {
		goto C
	}
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aw
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cm
	ax = 4620693217682128896
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aw
	Fn9070(m, a+976, 6, a+560, a+544)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+976))
	a8 = de
D:
	if base.F64_gt(a8, float64(0)) == 0 {
		goto e
	}
	cp = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cq
	Fn10157(m, a+928, a+528, 261248, 3275592)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ay
	cr = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cs
	Fn9900(m, a+960, a+512, a+496)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if base.I32_wrap_i64(aA) != 4 {
		goto E
	}
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aB
	ct = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cu
	aC = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aB
	Fn9070(m, a+944, 6, a+464, a+448)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+944))
	z = df
F:
	bc = float64(0)
	if base.F64_gt(z, bc)|base.F64_lt(z, bc) != 1 {
		goto G
	}
	if r != 4 {
		goto H
	}
	aD = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aD
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aE
	cx = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cy = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cx
	Fn9070(m, a+928, 6, a+416, a+400)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+928))
	B = dg
I:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 0 {
		goto J
	}
	bf = C
K:
	*(*float64)(unsafe.Add(b, uint32(l0))) = bf
	goto b
d:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto b
j:
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = as
	at = 4643211215818981376
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = at
	cd = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = as
	Fn9070(m, a+976, 6, a+96, a+80)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(b, uint32(a)+976))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto z
	}
	goto d
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		O = 0
		goto L
	}
	aU = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aU)), f)
	if base.F64_lt(t, float64(0)) != 0 {
		goto M
	}
	aV = t
N:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
L:
	P = O
	goto m
M:
	aV = base.F64_add(t, aU)
	goto N
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		S = 0
		goto O
	}
	aW = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aW)), g)
	if base.F64_lt(u, float64(0)) != 0 {
		goto P
	}
	aX = u
Q:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
O:
	T = S
	goto p
P:
	aX = base.F64_add(u, aW)
	goto Q
A:
	if d == 1 {
		U = l5
		goto R
	}
	cj = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ck
	Fn9067(m, a+928, a+624)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	U = a + 928
R:
	h = *(*float64)(unsafe.Add(b, uint32(U)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
T:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	a3 = base.F64_convert_i32_u(W & 128)
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = a3
	w = a3
	goto B
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		V = 0
		goto U
	}
	a1 = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), a1)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto V
	}
	a2 = v
W:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
U:
	W = V
	goto T
V:
	a2 = base.F64_add(v, a1)
	goto W
e:
	if r != 4 {
		goto X
	}
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aF
	aG = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aG
	cB = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	cC = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cB
	Fn9070(m, a+928, 6, a+368, a+352)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cE
	dh = *(*float64)(unsafe.Add(b, uint32(a)+992))
	E = dh
Y:
	bj = float64(0)
	if base.F64_gt(E, bj)|base.F64_lt(E, bj) != 1 {
		goto f
	}
	if q != 4 {
		goto Z
	}
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aH
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aI
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aI
	Fn9070(m, a+928, 6, a+320, a+304)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cK
	di = *(*float64)(unsafe.Add(b, uint32(a)+976))
	bn = di
aa:
	if base.F64_gt(bn, float64(0)) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto b
C:
	if p == 1 {
		X = a + 1008
		goto ab
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = co
	Fn9067(m, a+928, a+576)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	X = a + 928
ab:
	i = *(*float64)(unsafe.Add(b, uint32(X)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	a7 = base.F64_convert_i32_u(Z & 8)
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = a7
	a8 = a7
	goto D
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		Y = 0
		goto ae
	}
	a5 = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), a5)), i)
	if base.F64_lt(x, float64(0)) != 0 {
		goto af
	}
	a6 = x
ag:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
ae:
	Z = Y
	goto ad
af:
	a6 = base.F64_add(x, a5)
	goto ag
E:
	if aA == 1 {
		aa = a + 960
		goto ah
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cw
	Fn9067(m, a+928, a+480)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aa = a + 928
ah:
	j = *(*float64)(unsafe.Add(b, uint32(aa)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aj:
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = 1
	bb = base.F64_convert_i32_u(ac & 2)
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = bb
	z = bb
	goto F
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ab = 0
		goto ak
	}
	a9 = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a9)), j)
	if base.F64_lt(y, float64(0)) != 0 {
		goto al
	}
	ba = y
am:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
ak:
	ac = ab
	goto aj
al:
	ba = base.F64_add(y, a9)
	goto am
G:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
H:
	if d == 1 {
		ad = l5
		goto an
	}
	cz = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cA
	Fn9067(m, a+928, a+432)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ad = a + 928
an:
	k = *(*float64)(unsafe.Add(b, uint32(ad)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ap:
	B = base.F64_convert_i32_u(af & 1)
	goto I
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ae = 0
		goto aq
	}
	bd = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bd)), k)
	if base.F64_lt(A, float64(0)) != 0 {
		goto ar
	}
	be = A
as:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
aq:
	af = ae
	goto ap
ar:
	be = base.F64_add(A, bd)
	goto as
J:
	bf = float64(1)
	goto K
X:
	if d == 1 {
		ag = l5
		goto at
	}
	cF = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cG
	Fn9067(m, a+928, a+384)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ag = a + 928
at:
	l = *(*float64)(unsafe.Add(b, uint32(ag)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
av:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	bi = base.F64_convert_i32_u(ai & 2)
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = bi
	E = bi
	goto Y
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ah = 0
		goto aw
	}
	bg = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bg)), l)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ax
	}
	bh = D
ay:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
aw:
	ai = ah
	goto av
ax:
	bh = base.F64_add(D, bg)
	goto ay
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(l1)
	bP = *(*int32)(unsafe.Add(b, _consts[0]))
	am = bP + l1
	aJ = int64(*(*uint8)(unsafe.Add(b, uint32(am)+1056)))
	dj = *(*float64)(unsafe.Add(b, uint32(am)+1048))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	cN = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cN
	Fn10157(m, a+960, a+288, 376, 3275664)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cP
	Fn8763(m, a+752, a+272)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aK
	aL = 4688236491854315520
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cT
	Fn9218(m, a+944, a+256, a+240, a+224)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c3
	Fn9933(m, l0, a+208, a+192, a+176, a+160, a+144)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
Z:
	if p == 1 {
		aj = a + 1008
		goto az
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cM
	Fn9067(m, a+928, a+336)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aj = a + 928
az:
	n = *(*float64)(unsafe.Add(b, uint32(aj)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aB:
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 1
	bm = base.F64_convert_i32_u(al & 1)
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = bm
	bn = bm
	goto aa
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ak = 0
		goto aC
	}
	bk = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bk)), n)
	if base.F64_lt(F, float64(0)) != 0 {
		goto aD
	}
	bl = F
aE:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aC:
	al = ak
	goto aB
aD:
	bl = base.F64_add(F, bk)
	goto aE
r:
	if p == 1 {
		an = a + 1008
		goto aF
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = db
	Fn9067(m, a+928, a+32)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	an = a + 928
aF:
	o = *(*float64)(unsafe.Add(b, uint32(an)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aH:
	bq = base.F64_convert_i32_u(ap & 4)
	goto s
aG:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ao = 0
		goto aI
	}
	bo = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bo)), o)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aJ
	}
	bp = H
aK:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
aI:
	ap = ao
	goto aH
aJ:
	bp = base.F64_add(H, bo)
	goto aK
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var a3, b, a4, a5, K, L, w, c, a6, N, a7, a8, d, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var f, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, br, bs int64
	var bt, bu, x, bv, bw, ab, bx, by, bz, bA, bB, ac, bC, ad, ae, bD int64
	var af, ag, o, ah, ai, bE, bF, bG, bH, bI, bJ, bK, bL, bM, y, bN int64
	var p, aj, ak, al, bO, z, g, am, an, ao, bP, A, ap, aq, ar, as int64
	var bQ, B, bR, bS, bT, bU, bV, bW, bX, bY, bZ, C, b0, q, at, au int64
	var av, b1, D, aw, ax, ay, b2, E, az, aA, aB, aC, b3, F, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, G, cd, r, aD, aE, aF, ce, H, aG int64
	var aH, aI, cf, I, aJ, aK, aL, cg, J, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, aM, aN, s, aO, aP, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var aQ, aR, t, aS, aT, cz, cA, cB, cC, cD, cE, cF, cG, cH, aU, aV int64
	var u, aW, aX, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aY, aZ, v, a0 int64
	var a1, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, a2, c4, h, c5, c6, c7, c8, c9, da, db, dc, dd, i, e, j float64
	var de, k, l, df, n, dg, dh, di, dj float64
	a3 = m.G0
	b = a3 - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(a4-(b+1328)) < 131073 {
		goto k
	}
	Fn8678(m, b+1328)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if O != f {
		Q = O
		goto u
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l4))) = 4684045978162954240
	Q = P
u:
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l8)+8)))
	if R != 0 {
		T = R
		goto v
	}
	S = 2
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	T = S
v:
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l9)+8)))
	if U != 0 {
		W = U
		goto w
	}
	V = 2
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l9))) = 0
	W = V
w:
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l10)+8)))
	if X != 0 {
		Z = X
		goto x
	}
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(l10)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l10))) = 0
	Z = Y
x:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l11)+8)))
	if aa == 0 {
		goto y
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l11)))
	K = base.I32_wrap_i64(aa)
	a2 = c3
z:
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	c4 = *(*float64)(unsafe.Add(a, uint32(l10)))
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	c5 = *(*float64)(unsafe.Add(a, uint32(l8)))
	c6 = *(*float64)(unsafe.Add(a, uint32(l9)))
	c7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	L = 9
	Fn9120(m, b+1264, L)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	c = w + base.I32_trunc_sat_f64_u(c8)
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = c9
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = c7
	a6 = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681501158500466688
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(Q)
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bv)
	da = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = da
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = c6
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = c5
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = a2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = c4
	N = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	if N != 0 {
		goto A
	}
	a7 = Fn10115(m, 180040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(a7)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bz
	Fn9394(m, b+1216, b+824, 2166144, b+808)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
B:
	d = w + l1
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = db
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bB
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ac
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	Fn10157(m, b+1280, b+792, 98440, 2769000)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ae
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bD
	dc = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ad
	Fn10157(m, b+1216, b+776, 139696, 2769072)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ag
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = o
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ah
	ai = 4684039930849001472
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = o
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ai
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bJ
	Fn9924(m, b+1216, b+760, b+744, b+728, b+712, b+696, b+680)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bK
	dd = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dd
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bM
	Fn10157(m, b+1216, b+664, 130592, 2769144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = y
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bN
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p
	i = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aj = y + -1
	if 3 < uint64(aj) {
		goto b
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto C
	}
	ak = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ak) {
		goto D
	}
	al = ak
E:
	z = al
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = z
	e = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	g = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	am = g + -1
	if 3 < uint64(am) {
		goto c
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto F
	}
	an = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(an) {
		goto G
	}
	ao = an
H:
	A = ao
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = A
	j = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto d
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	ar = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ar) {
		goto J
	}
	as = ar
K:
	B = as
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = B
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	Fn9895(m, b+1216, b+648, b+632, b+616, 5, b+1112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bX
	de = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = de
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	Fn10157(m, b+1216, b+600, 135176, 2769216)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = C
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	at = C + -1
	if 3 < uint64(at) {
		goto e
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	au = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(au) {
		goto M
	}
	av = au
N:
	D = av
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = D
	aw = g + -1
	if 3 < uint64(aw) {
		goto f
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	ax = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(ax) {
		goto P
	}
	ay = ax
Q:
	E = ay
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E
	l = *(*float64)(unsafe.Add(a, uint32(l6)))
	az = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aA = az + -1
	if 3 < uint64(aA) {
		goto g
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	aB = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aB) {
		goto S
	}
	aC = aB
T:
	F = aC
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = F
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b9
	Fn9895(m, b+1216, b+584, b+568, b+552, 5, b+1040)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ca
	df = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = df
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	Fn10157(m, b+1216, b+536, 127048, 2769288)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = G
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cd
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aD = G + -1
	if 3 < uint64(aD) {
		goto h
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	aE = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aE) {
		goto V
	}
	aF = aE
W:
	H = aF
r:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	aG = g + -1
	if 3 < uint64(aG) {
		goto i
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	aH = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aH) {
		goto Y
	}
	aI = aH
Z:
	I = aI
s:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	aJ = x + -1
	if 3 < uint64(aJ) {
		goto j
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aa
	}
	aK = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aK) {
		goto ab
	}
	aL = aK
ac:
	J = aL
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	Fn9895(m, b+1216, b+520, b+504, b+488, 5, b+968)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cn
	dg = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dg
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cp
	Fn10157(m, b+1216, b+472, 130528, 2769360)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aN
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = s
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aO
	aP = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aM
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	cu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	Fn9924(m, b+1216, b+456, b+440, b+424, b+408, b+392, b+376)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cw
	dh = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dh
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cy
	Fn10157(m, b+1216, b+360, 124360, 2769432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aR
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	aT = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aQ
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	cD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	Fn9924(m, b+1216, b+344, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cF
	di = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = di
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	Fn10157(m, b+1216, b+248, 135192, 2769504)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aV
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	aX = 4683885174587392000
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aU
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	cM = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cN
	Fn9924(m, b+1216, b+232, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cO
	dj = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dj
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	Fn10157(m, b+1216, b+136, 135208, 2769576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aZ
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	a1 = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	cV = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cW
	Fn9924(m, b+1216, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		goto ad
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ae:
	m.G0 = b + 3376
	return
a:
	return
y:
	*(*int64)(unsafe.Add(a, uint32(l11)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l11))) = 0
	K = 2
	a2 = float64(0)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(N)
	goto B
b:
	z = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
C:
	if base.F64_ge(i, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
af:
	bO = Fn9997(m, i)
	a = m.M
	z = bO
	goto l
D:
	al = 9221120237041090560
	goto E
c:
	A = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
F:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
ag:
	bP = Fn9997(m, e)
	a = m.M
	A = bP
	goto m
G:
	ao = 9221120237041090560
	goto H
d:
	B = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto n
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ah:
	bQ = Fn9997(m, j)
	a = m.M
	B = bQ
	goto n
J:
	as = 9221120237041090560
	goto K
e:
	D = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ai:
	b1 = Fn9997(m, k)
	a = m.M
	D = b1
	goto o
M:
	av = 9221120237041090560
	goto N
f:
	E = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto p
O:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
aj:
	b2 = Fn9997(m, e)
	a = m.M
	E = b2
	goto p
P:
	ay = 9221120237041090560
	goto Q
g:
	F = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
R:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ak:
	b3 = Fn9997(m, l)
	a = m.M
	F = b3
	goto q
S:
	aC = 9221120237041090560
	goto T
h:
	H = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
al:
	ce = Fn9997(m, n)
	a = m.M
	H = ce
	goto r
V:
	aF = 9221120237041090560
	goto W
i:
	I = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto s
X:
	if base.F64_ge(e, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto i
	}
am:
	cf = Fn9997(m, e)
	a = m.M
	I = cf
	goto s
Y:
	aI = 9221120237041090560
	goto Z
j:
	J = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
aa:
	if base.F64_ge(h, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto j
	}
an:
	cg = Fn9997(m, h)
	a = m.M
	J = cg
	goto t
ab:
	aL = 9221120237041090560
	goto ac
ad:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c2
	goto ae
}
func Fn8276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, aZ, a0, I, c, f, a1, g, x, a2, J, K, L, a3, a4 int32
	var N, h, a5, i, y, a6, O, P, Q, a7, a8, a9, ba, R, j, bb int32
	var k, z, bc, S, T, U, bd, be, bf, bg, bh, V, bi, bj, bk, bl int32
	var bm, bn, bo, l, bp, W, bq, br, bs, bt, X, n, bu, o, A, bv int32
	var Y, Z, aa, bw, bx, ab, p, by, q, B, bz, ac, ad, ae, bA, bB int32
	var bC, af, r, bD, s, C, bE, ag, ah, ai, bF, bG, bH, bI, aj, t int32
	var bJ, u, D, bK, ak, al, am, bL, bM, bN, an, ao, ap, aq, v, bO int32
	var w, E, bP, ar, as, at, bQ, bR, bS, bT, bU, bV, bW, au, bX, bY int32
	var bZ, b0, b1 int32
	var d, b2, b3, b4, b5, av, aw, b6, b7, b8, b9, ca, cb, ax, ay, cc int64
	var cd, az, aA, ce, cf, aB, cg, ch, ci, cj, ck, cl, aC, aD, cm, cn int64
	var aE, aF, co, cp, aG, cq, cr, cs, ct, aH, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aI, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aJ, aK int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, dk, dl, dm, aL, aM, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var F, dx, aN, dy, dz, aO, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, aP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, aQ, aR, d9, ea, aS, aT, eb, ec, ed, ee, ef, eg float64
	var eh, ei, ej, ek, el, em, e, aU, G, aV, aW, H, aX, en, eo, ep float64
	aY = m.G0
	b = aY - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aZ-(b+1264)) < 131073 {
		goto d
	}
	Fn8678(m, b+1264)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto n
	}
	f = I
o:
	if f == 0 {
		g = I
		goto p
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a1
p:
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[52])))
	if int32(uint32(x)>>16) != g {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	J = c + a2
	K = x & 65535
	L = K << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b3
	d6 = *(*float64)(unsafe.Add(a, uint32(J+L+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d6
q:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b7
	Fn9881(m, b+1056, b+896, b+880)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	N = 0
	d7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto r
	}
	h = N
s:
	if h == 0 {
		i = N
		goto t
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a5
t:
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[53])))
	if int32(uint32(y)>>16) != i {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	O = c + a6
	P = y & 65535
	Q = P << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b9
	d8 = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d8
u:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ax
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	Fn9881(m, b+1056, b+848, b+832)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = az
	aA = 4639165013028765696
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aA
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aA
	Fn9906(m, b+1040, b+816, b+800)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aB+-1) {
		goto v
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		goto b
	}
w:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dP
	Fn10155(m, b+1232, b+768, 245448, 3277752, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	au = c + l1
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(au)+144)))
	ep = *(*float64)(unsafe.Add(a, uint32(au)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dQ
	Fn10157(m, b+1168, b+752, 240680, 3277824)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dS
	Fn10155(m, b+1152, b+736, 245536, 3277896, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dU
	Fn10157(m, b+1136, b+720, 262944, 3277968)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dX
	Fn9876(m, b+1008, b+704, b+688, b+672, b+656)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d4
	Fn10015(m, b+640)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	f = base.I32_trunc_sat_f64_u(d5)
	goto o
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b5
	Fn9162(m, b+1056, b+912, 268928, 3277608)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(d7)
	goto s
f:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cb
	Fn9162(m, b+1056, b+864, 264528, 3277680)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto u
b:
	R = 0
	d9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto x
	}
	j = R
y:
	if j == 0 {
		k = R
		goto z
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bb
z:
	if k == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[54])))
	if int32(uint32(z)>>16) != k {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	S = c + bc
	T = z & 65535
	U = T << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	ea = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ea
A:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aC
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cn
	Fn9881(m, l0, b+608, b+592)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aE
	aF = 4639165013028765696
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aF
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	Fn9906(m, b+992, b+576, b+560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aG+-1) {
		goto B
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto c
	}
C:
	X = 0
	ee = *(*float64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 7 {
		goto D
	}
	n = X
E:
	if n == 0 {
		o = X
		goto F
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bu
F:
	if o == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[55])))
	if int32(uint32(A)>>16) != o {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + bv
	Z = A & 65535
	aa = Z << 3
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c0
	ef = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ef
G:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aJ
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c4
	Fn9881(m, b+1056, b+512, b+496)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c6
	ab = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto H
	}
	p = ab
I:
	if p == 0 {
		q = ab
		goto J
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = by
J:
	if q == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[56])))
	if int32(uint32(B)>>16) != q {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + bz
	ad = B & 65535
	ae = ad << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c8
	eh = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eh
K:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bB == 0 {
		goto L
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	Fn9166(m, b+1216, b+464, 134080, b+448, 3278760, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = di
	af = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto M
	}
	r = af
N:
	if r == 0 {
		s = af
		goto O
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bD
O:
	if s == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[57])))
	if int32(uint32(C)>>16) != s {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + bE
	ah = C & 65535
	ai = ah << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dk
	ej = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = ej
P:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aL
	Fn10157(m, b+1056, b+416, 262976, 3278904)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = do
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bH == 0 {
		goto Q
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ds
	Fn9166(m, b+1200, b+400, 262976, b+384, 3278976, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aj = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto R
	}
	t = aj
S:
	if t == 0 {
		u = aj
		goto T
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bJ
T:
	if u == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[58])))
	if int32(uint32(D)>>16) != u {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ak = c + bK
	al = D & 65535
	am = al << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	el = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = el
U:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = F
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dx
	if base.I32_wrap_i64(F) != 4 {
		goto V
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dz
	aO = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aN
	Fn9070(m, b+1232, 6, b+336, b+320)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	H = em
W:
	aX = float64(0)
	if base.F64_gt(H, aX)|base.F64_lt(H, aX) != 1 {
		goto X
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dD
	aq = 0
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto Y
	}
	v = aq
Z:
	if v == 0 {
		w = aq
		goto aa
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bO
aa:
	if w == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[59])))
	if int32(uint32(E)>>16) != w {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ar = c + bP
	as = E & 65535
	at = as << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dF
	eo = *(*float64)(unsafe.Add(a, uint32(ar+at+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = eo
m:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dJ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if bR == 0 {
		goto ab
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	Fn9166(m, b+1184, b+288, 134096, b+272, 3279192, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
X:
	m.G0 = b + 3312
	return
v:
	if aB == 0 {
		goto b
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ch
	ba = Fn10003(m, b+784)
	a = m.M
	if ba != 0 {
		goto w
	}
	goto b
x:
	j = base.I32_trunc_sat_f64_u(d9)
	goto y
g:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cl
	Fn9162(m, b+1056, b+624, 277096, 3278040)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto A
c:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ct
	Fn10155(m, b+1232, b+256, 245448, 3278112, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = c + l1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(V)+144)))
	eb = *(*float64)(unsafe.Add(a, uint32(V)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aH
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cu
	Fn10157(m, b+1168, b+240, 240712, 3278184)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cw
	Fn10155(m, b+1152, b+224, 245536, 3278256, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	Fn10157(m, b+1136, b+208, 262944, 3278328)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cA
	Fn10155(m, b+1120, b+192, 45304, 3278400, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cC
	Fn10155(m, b+1104, b+176, 245536, 3278472, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	Fn10157(m, b+1088, b+160, 128016, 3278544)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	Fn9885(m, b+1056, b+144, b+128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	Fn9120(m, b+1072, 2)
	a = m.M
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	l = c + base.I32_trunc_sat_f64_u(ed)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cJ)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ec
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bp)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if W != 0 {
		goto ac
	}
	bq = Fn10115(m, 289744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bq)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	Fn9394(m, b+1056, b+112, 2218920, b+96)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
ad:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	Fn9933(m, b+944, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	Fn10015(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if aG == 0 {
		goto c
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	bg = Fn10003(m, b+544)
	a = m.M
	if bg != 0 {
		goto C
	}
	goto c
ac:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(W)
	goto ad
D:
	n = base.I32_trunc_sat_f64_u(ee)
	goto E
h:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c2
	Fn9162(m, b+1056, b+528, 262568, 3278616)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto G
H:
	p = base.I32_trunc_sat_f64_u(eg)
	goto I
i:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = da
	Fn9162(m, b+1056, b+480, 134080, 3278688)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto K
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	r = base.I32_trunc_sat_f64_u(ei)
	goto N
j:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dm
	Fn9162(m, b+1056, b+432, 245536, 3278832)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto P
R:
	t = base.I32_trunc_sat_f64_u(ek)
	goto S
k:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dw
	Fn9162(m, b+1056, b+368, 244056, 3279048)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto U
V:
	if F == 1 {
		an = b + 1248
		goto ae
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	Fn9067(m, b+1056, b+352)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	an = b + 1056
ae:
	e = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	aW = base.F64_convert_i32_u(ap & 256)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aW
	H = aW
	goto W
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ao = 0
		goto ah
	}
	aU = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aU)), e)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ai
	}
	aV = G
aj:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ah:
	ap = ao
	goto ag
ai:
	aV = base.F64_add(G, aU)
	goto aj
Y:
	v = base.I32_trunc_sat_f64_u(en)
	goto Z
l:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dH
	Fn9162(m, b+1056, b+304, 134096, 3279120)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn9789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, b, aZ, a0, P, a1, a2, a3, a4, a5, a6, a7, Q, a8, q, a9 int32
	var R, r, ba, S, bb, bc, T, bd, be, bf, s, bg, U, bh, bi, bj int32
	var bk, bl, t, bm, V, bn, u, bo, W, bp, bq, br, v, bs, X, bt int32
	var bu, bv, bw, bx, Y, Z, by, bz, bA, bB, aa, bC, bD, ab, bE, ac int32
	var ad, ae, af, bF, w, bG, bH, bI, ag, bJ, D, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, ah, bT, bU, ai, bV, x, bW, aj int32
	var c, bX, bY, bZ, b0, b1, b2, b3, b4, d, b5, b6, ak, b7, b8, b9 int64
	var ca, al, cb, cc, cd, ce, cf, E, l, F, cg, ch, ci, cj, am, an int64
	var ao, ap, ck, aq, ar, cl, as, at, cm, cn, co, g, y, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, au, cD, cE, av, cF int64
	var cG, cH, cI, G, cJ, cK, cL, aw, cM, cN, cO, cP, cQ, ax, cR, cS int64
	var cT, cU, cV, cW, cX, o, cY, cZ, c0, c1, ay, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, i, az, da, db, dc, dd, de, df, dg, dh, di, dj, aA int64
	var dk, dl, aB, dm, dn, do, dp, dq, dr, H, ds, dt, aC, du, dv, dw int64
	var dx, dy, aD, dz, dA, dB, dC, dD, aE, dE, aF, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, j int64
	var dP, e, I, dQ, J, f, dR, aG, aH, aI, dS, K, z, h, dT, aJ float64
	var aK, aL, aM, aN, aO, aP, dU, A, aQ, dV, p, aR, n, aS, aT, aU float64
	var B, aV, L, C, aW, dW, dX, aX, N, dY, O, k float64
	_, _, _ = a8, bn, bp
	aY = m.G0
	b = aY - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aZ-(b+1008)) < 131073 {
		goto p
	}
	Fn8678(m, b+1008)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
p:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+base.I32_trunc_sat_f64_u(dP))))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a2)
L:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	Fn9788(m, b+3072, b+816, b+800)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	d = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4679239875398991872
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ak
	if d != ak {
		goto M
	}
	if base.F64_gt(e, float64(65535)) == 0 {
		goto q
	}
N:
	I = float64(2)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = I
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if cb != al {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_add(dQ, I)
Q:
	if d != 1 {
		goto R
	}
	if base.F64_eq(e, float64(10)) != 0 {
		goto r
	}
	if base.F64_eq(e, float64(13)) != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = e
	if base.F64_ge(e, float64(127462)) == 0 {
		goto c
	}
	if base.F64_le(e, float64(127487)) == 0 {
		goto c
	}
S:
	K = float64(1)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = K
	z = K
U:
	h = *(*float64)(unsafe.Add(a, uint32(b)+960))
	g = *(*int64)(unsafe.Add(a, uint32(b)+968))
	y = g & -129
	bn = base.B2i32(y != 67)
	if y != 67 {
		goto V
	}
	u = -32
W:
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if bo != base.I32_trunc_sat_f64_u(h) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = 0
X:
	W = u + 4
	if W != 0 {
		u = W
		goto W
	}
V:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = g
	bp = base.B2i32(g != 1)
	if g != 1 {
		goto t
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if cp != 1 {
		goto t
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_lt(h, dT) != 0 {
		goto e
	}
	k = h
	j = g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 3088
	return
a:
	return
K:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bY
	Fn9872(m, b+976, b+832)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto L
q:
	I = float64(1)
	goto O
M:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ca
	a5 = Fn10149(m, b+784, b+768)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 1 {
		goto N
	}
	goto q
P:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cf
	Fn9558(m, b+960, b+752, b+736)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto Q
f:
	if F != 67 {
		goto Y
	}
	t = -32
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	if bm != base.I32_trunc_sat_f64_u(f) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = 0
aa:
	V = t + 4
	if V != 0 {
		t = V
		goto Z
	}
Y:
	k = f
	j = l
	goto b
u:
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = at
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9558(m, b+3072, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	k = dS
	j = co
	goto b
c:
	K = float64(0)
	goto T
v:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	ao = 4683495535154298880
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ao
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ck
	bh = Fn10149(m, b+720, b+704)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 2 <= uint32(bh) {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	aq = 4683497253141217280
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aq
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cl
	bj = Fn10149(m, b+688, b+672)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj < 1 {
		goto S
	}
	goto c
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = *(*int64)(unsafe.Add(a, uint32(b)+968))
	F = l & -129
	if F != 67 {
		goto ab
	}
	r = -32
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	if ba != base.I32_trunc_sat_f64_u(f) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))) = 0
ad:
	S = r + 4
	if S != 0 {
		r = S
		goto ac
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = f
	if P != 195 {
		goto d
	}
	if l != 1 {
		goto d
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto d
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = bc + base.I32_trunc_sat_f64_u(dR)
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(f, base.F64_convert_i32_s(bd)) == bb {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(T+base.I32_trunc_sat_f64_u(f))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	aG = base.F64_convert_i32_u(be)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aG
	aI = aG
ae:
	if base.F64_eq(aI, float64(10)) != 0 {
		goto w
	}
	goto f
x:
	if base.I32_wrap_i64(d) != 1 {
		goto v
	}
	if Q != 13 {
		goto v
	}
	goto s
r:
	J = *(*float64)(unsafe.Add(a, uint32(b)+960))
	E = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if E&-129 != 67 {
		k = J
		j = E
		goto b
	}
	q = -32
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if a9 != base.I32_trunc_sat_f64_u(J) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))) = 0
ag:
	R = q + 4
	if R != 0 {
		q = R
		goto af
	}
	k = J
	j = E
	goto b
R:
	Q = base.I32_trunc_sat_f64_u(e)
	a8 = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto x
	}
	if Q != 10 {
		goto x
	}
	goto r
w:
	if F != 67 {
		goto ah
	}
	s = -32
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if bg != base.I32_trunc_sat_f64_u(f) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = 0
aj:
	U = s + 4
	if U != 0 {
		s = U
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	goto u
ak:
	if base.I32_wrap_i64(am) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aH) != 10 {
		goto f
	}
	goto w
d:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cj
	Fn9869(m, b+944, b+48, b+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+944))
	am = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if am != 1 {
		goto ak
	}
	aI = aH
	goto ae
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	an = 1
	if l != an {
		goto u
	}
	k = base.F64_add(f, float64(1))
	j = an
	goto b
al:
	if y != 67 {
		k = h
		j = g
		goto b
	}
	x = -32
am:
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if bW != base.I32_trunc_sat_f64_u(h) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = 0
an:
	aj = x + 4
	if aj != 0 {
		x = aj
		goto am
	}
	k = h
	j = g
	goto b
g:
	goto al
e:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = h
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	Fn9788(m, b+896, b+624, b+608)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	Fn9787(m, b+880, b+592)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cA
	Fn9787(m, b+864, b+576)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	Fn9785(m, b+976, b+560)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(au+-1) {
		goto ao
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto h
	}
y:
	G = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = G
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	if 1 < uint64(G+-1) {
		goto ap
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto i
	}
z:
	p = *(*float64)(unsafe.Add(a, uint32(b)+944))
	o = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = p
	if 1 < uint64(o+-1) {
		goto aq
	}
	aR = float64(0)
	if base.F64_gt(p, aR)|base.F64_lt(p, aR) != 1 {
		goto j
	}
	n = p
	i = o
k:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	az = i + -1
	if 1 < uint64(az) {
		goto ar
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto l
	}
as:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = i
	if uint64(az) < 2 {
		B = n
		aB = i
		goto A
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dl
	bK = Fn10003(m, b+320)
	a = m.M
	if bK == 0 {
		goto B
	}
	L = n
	H = i
at:
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = H
	if uint64(H+-1) <= 1 {
		C = L
		goto m
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dt
	bO = Fn10003(m, b+240)
	a = m.M
	if bO != 0 {
		goto C
	}
	goto g
t:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ct
	bq = Fn10149(m, b+656, b+640)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != -1 {
		goto g
	}
	if y != 67 {
		goto e
	}
	v = -32
au:
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if bs != base.I32_trunc_sat_f64_u(h) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = 0
av:
	X = v + 4
	if X != 0 {
		v = X
		goto au
	}
	goto e
h:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+912))
	av = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if av != 1 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	Y = base.F64_eq(aL, float64(8205))
	if Y != 0 {
		goto ax
	}
	aM = float64(0)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aM
	if Y != 0 {
		goto D
	}
n:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cI
	goto y
ao:
	if au == 0 {
		goto h
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	bx = Fn10003(m, b+544)
	a = m.M
	if bx != 0 {
		goto y
	}
	goto h
D:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cG
	Fn9786(m, b+944, b+528)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto n
aw:
	if base.I32_wrap_i64(av) == 1 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
	goto n
ax:
	aM = float64(1)
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	Z = base.I32_trunc_sat_f64_u(aL)
	if Z == 8205 {
		goto aA
	}
	aN = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aN
	if Z != 8205 {
		goto n
	}
	goto D
aA:
	aN = float64(1)
	goto aB
i:
	if base.F64_eq(z, float64(1)) != 0 {
		goto aC
	}
	A = float64(0)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = A
	aQ = float64(0)
	if base.F64_gt(A, aQ)|base.F64_lt(A, aQ) != 1 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683497253141217280
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ax
	cR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cR != ax {
		goto aF
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ab = base.F64_le(dV, float64(127487))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ab)
aE:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cX
	goto z
ap:
	if G == 0 {
		goto i
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	bz = Fn10003(m, b+512)
	a = m.M
	if bz != 0 {
		goto z
	}
	goto i
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683495535154298880
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aw
	cM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cM != aw {
		goto aH
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aa = base.F64_ge(dU, float64(127462))
aI:
	A = base.F64_convert_i32_u(aa)
	goto aD
aH:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cQ
	bA = Fn10149(m, b+496, b+480)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aa = base.B2i32(uint32(bA) < 2)
	goto aI
aF:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cV
	bC = Fn10149(m, b+464, b+448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = base.B2i32(bC < 1)
	goto aG
j:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c1
	ay = 2
	ac = Fn10129(m, b+416, 1233976, 1)
	a = m.M
	if ac != 0 {
		goto aJ
	}
	n = base.F64_convert_i32_s(ac)
	i = ay
	goto k
aq:
	if o == 0 {
		goto j
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cZ
	bE = Fn10003(m, b+432)
	a = m.M
	if bE != 0 {
		n = p
		i = o
		goto k
	}
	goto j
aJ:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c3
	ad = Fn10129(m, b+400, 1233976, 1)
	a = m.M
	if ad != 0 {
		w = ad
		goto o
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c5
	ae = Fn10129(m, b+384, 1233984, 1)
	a = m.M
	if ae != 0 {
		w = ae
		goto o
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c7
	af = Fn10129(m, b+368, 1233992, 2)
	a = m.M
	if af != 0 {
		w = af
		goto o
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c9
	bF = Fn10129(m, b+352, 1234000, 3)
	a = m.M
	w = bF
o:
	n = base.F64_convert_i32_s(w)
	i = ay
	goto k
C:
	if base.F64_ne(z, float64(1)) != 0 {
		N = z
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683495535154298880
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aC
	du = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if du != aC {
		goto aK
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ge(dW, float64(127462)) != 0 {
		goto F
	}
aL:
	N = float64(1)
E:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	dE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4679239875398991872
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aF
	if aE != aF {
		goto aM
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ai = base.F64_gt(dY, float64(65535))
aN:
	if ai != 0 {
		goto aO
	}
	O = float64(1)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	if g != 1 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_add(h, O)
G:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dO
	z = N
	goto U
m:
	aW = float64(0)
	if base.F64_gt(C, aW)|base.F64_lt(C, aW) != 1 {
		goto g
	}
	goto C
B:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn
	bL = Fn10129(m, b+224, 1234000, 3)
	a = m.M
	if bL != 0 {
		goto H
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	bM = Fn10129(m, b+208, 1199688, 1)
	a = m.M
	if bM != 0 {
		goto H
	}
	C = float64(0)
	goto m
A:
	aV = float64(0)
	if base.F64_gt(B, aV)|base.F64_lt(B, aV) == 1 {
		L = B
		H = aB
		goto at
	}
	goto B
l:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	bH = Fn10129(m, b+304, 1233992, 2)
	a = m.M
	if bH != 0 {
		goto I
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	bI = Fn10129(m, b+288, 1233984, 1)
	a = m.M
	if bI != 0 {
		goto I
	}
	D = 0
J:
	aA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	aU = base.F64_convert_i32_s(D)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aU
	B = aU
	aB = aA
	goto A
ar:
	if i == 0 {
		goto l
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = db
	bG = Fn10003(m, b+336)
	a = m.M
	if bG != 0 {
		goto as
	}
	goto l
I:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	ag = Fn10129(m, b+272, 1233984, 1)
	a = m.M
	if ag != 0 {
		D = ag
		goto J
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dj
	bJ = Fn10129(m, b+256, 1199688, 1)
	a = m.M
	D = bJ
	goto J
H:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dr
	bN = Fn10129(m, b+192, 1199688, 1)
	a = m.M
	C = base.F64_convert_i32_s(bN)
	goto m
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4683497253141217280
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aD
	dz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if dz != aD {
		goto aR
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ah = base.F64_le(dX, float64(127487))
aS:
	if ah != 0 {
		goto aT
	}
	aX = float64(1)
aU:
	N = aX
	goto E
aK:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	bP = Fn10149(m, b+176, b+160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if 1 < uint32(bP) {
		goto aL
	}
	goto F
aR:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	bR = Fn10149(m, b+144, b+128)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ah = base.B2i32(bR < 1)
	goto aS
aT:
	aX = float64(2)
	goto aU
aM:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	bT = Fn10149(m, b+112, b+96)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ai = base.B2i32(bT == 1)
	goto aN
aO:
	O = float64(2)
	goto aP
aQ:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	Fn9559(m, b+944, b+80, b+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn9953(m *base.Module) {
	a := m.M
	var al, b, am, an, f, ao, ap, aq, ar, as, at, au, av, aw, c, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9 int32
	var i, C, D, ba, bb, j, E, F, bc, bd, k, G, H, be, bf, l int64
	var I, J, bg, bh, n, K, L, bi, bj, e, d, y, N, O, bk, bl int64
	var o, P, Q, bm, bn, R, w, S, T, bo, bp, p, U, V, bq, br int64
	var q, W, X, g, bs, bt, bu, Y, Z, z, h, bv, bw, aa, bx, by int64
	var bz, r, ab, ac, bA, bB, s, ad, ae, bC, bD, t, af, ag, bE, bF int64
	var u, ah, ai, bG, bH, v, aj, ak, bI, bJ, A, B, x int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = at, av, ay, aA, aC, aE, aK, aM, aO, aQ, aS, aU, aV
	al = m.G0
	b = al - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(am-(b+1648)) < 131073 {
		goto b
	}
	Fn8678(m, b+1648)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = f
	*(*int32)(unsafe.Add(a, _consts[62])) = f
	*(*int32)(unsafe.Add(a, _consts[63])) = f
	*(*int32)(unsafe.Add(a, _consts[64])) = f
	*(*int32)(unsafe.Add(a, _consts[65])) = f
	*(*int32)(unsafe.Add(a, _consts[66])) = f
	*(*int32)(unsafe.Add(a, _consts[67])) = f
	*(*int32)(unsafe.Add(a, _consts[68])) = f
	*(*int32)(unsafe.Add(a, _consts[69])) = f
	*(*int32)(unsafe.Add(a, _consts[70])) = f
	*(*int32)(unsafe.Add(a, _consts[71])) = f
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = i
	C = 4658868261398511616
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
	Fn9405(m, b+1632, b+800, b+784, b+768)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[72])) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[73])) = bb
	*(*int32)(unsafe.Add(a, _consts[74])) = ap
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = j
	E = 4662597804839927808
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = E
	Fn9405(m, b+1632, b+752, b+736, b+720)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[75])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[76])) = bd
	*(*int32)(unsafe.Add(a, _consts[77])) = ar
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = k
	G = 4663415841490993152
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	Fn9405(m, b+1632, b+704, b+688, b+672)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	be = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[78])) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[79])) = bf
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l
	I = 4664568129676902400
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	Fn9405(m, b+1632, b+656, b+640, b+624)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[80])) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[81])) = bh
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = n
	K = 4697659169065402368
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = K
	Fn9405(m, b+1632, b+608, b+592, b+576)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = 0
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[82])) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[83])) = bj
	*(*int32)(unsafe.Add(a, _consts[84])) = -1
	e = 1
	*(*int64)(unsafe.Add(a, _consts[85])) = e
	d = 0
	*(*int64)(unsafe.Add(a, _consts[86])) = d
	*(*int64)(unsafe.Add(a, _consts[87])) = e
	*(*int64)(unsafe.Add(a, _consts[88])) = d
	*(*int64)(unsafe.Add(a, _consts[89])) = e
	*(*int64)(unsafe.Add(a, _consts[90])) = d
	*(*int64)(unsafe.Add(a, _consts[91])) = e
	*(*int64)(unsafe.Add(a, _consts[92])) = d
	*(*int64)(unsafe.Add(a, _consts[93])) = d
	*(*int64)(unsafe.Add(a, _consts[94])) = e
	*(*int32)(unsafe.Add(a, _consts[95])) = c
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, _consts[97])) = c
	*(*int32)(unsafe.Add(a, _consts[98])) = c
	*(*int32)(unsafe.Add(a, _consts[99])) = c
	*(*int32)(unsafe.Add(a, _consts[100])) = c
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	*(*int64)(unsafe.Add(a, _consts[102])) = d
	*(*int64)(unsafe.Add(a, _consts[103])) = e
	*(*int64)(unsafe.Add(a, _consts[104])) = d
	*(*int64)(unsafe.Add(a, _consts[105])) = e
	*(*int64)(unsafe.Add(a, _consts[106])) = d
	y = 2
	*(*int64)(unsafe.Add(a, _consts[107])) = y
	*(*int64)(unsafe.Add(a, _consts[108])) = d
	*(*int64)(unsafe.Add(a, _consts[109])) = e
	*(*int64)(unsafe.Add(a, _consts[110])) = y
	*(*int64)(unsafe.Add(a, _consts[111])) = d
	*(*int64)(unsafe.Add(a, _consts[112])) = e
	*(*int64)(unsafe.Add(a, _consts[113])) = d
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	*(*int32)(unsafe.Add(a, _consts[116])) = c
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	*(*int64)(unsafe.Add(a, _consts[120])) = d
	*(*int64)(unsafe.Add(a, _consts[121])) = e
	*(*int64)(unsafe.Add(a, _consts[122])) = d
	*(*int64)(unsafe.Add(a, _consts[123])) = e
	*(*int64)(unsafe.Add(a, _consts[124])) = d
	*(*int64)(unsafe.Add(a, _consts[125])) = e
	*(*int32)(unsafe.Add(a, _consts[126])) = 1
	*(*int64)(unsafe.Add(a, _consts[127])) = e
	*(*int64)(unsafe.Add(a, _consts[128])) = d
	*(*int64)(unsafe.Add(a, _consts[129])) = d
	*(*int64)(unsafe.Add(a, _consts[130])) = e
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	*(*int32)(unsafe.Add(a, _consts[132])) = c
	*(*int32)(unsafe.Add(a, _consts[133])) = c
	*(*int32)(unsafe.Add(a, _consts[134])) = c
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	*(*int32)(unsafe.Add(a, _consts[137])) = c
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	*(*int64)(unsafe.Add(a, _consts[139])) = e
	*(*int64)(unsafe.Add(a, _consts[140])) = d
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*int32)(unsafe.Add(a, _consts[142])) = c
	*(*int64)(unsafe.Add(a, _consts[143])) = e
	*(*int64)(unsafe.Add(a, _consts[144])) = d
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	*(*int32)(unsafe.Add(a, _consts[146])) = c
	*(*int64)(unsafe.Add(a, _consts[147])) = e
	*(*int64)(unsafe.Add(a, _consts[148])) = d
	*(*int64)(unsafe.Add(a, _consts[149])) = e
	*(*int64)(unsafe.Add(a, _consts[150])) = d
	*(*int64)(unsafe.Add(a, _consts[151])) = e
	*(*int64)(unsafe.Add(a, _consts[152])) = d
	*(*int32)(unsafe.Add(a, _consts[153])) = c
	*(*int64)(unsafe.Add(a, _consts[154])) = y
	*(*int64)(unsafe.Add(a, _consts[155])) = d
	*(*int64)(unsafe.Add(a, _consts[156])) = e
	*(*int64)(unsafe.Add(a, _consts[157])) = d
	*(*int64)(unsafe.Add(a, _consts[158])) = y
	*(*int64)(unsafe.Add(a, _consts[159])) = d
	*(*int64)(unsafe.Add(a, _consts[160])) = e
	*(*int64)(unsafe.Add(a, _consts[161])) = d
	*(*int32)(unsafe.Add(a, _consts[162])) = c
	*(*int32)(unsafe.Add(a, _consts[163])) = c
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	*(*int32)(unsafe.Add(a, _consts[165])) = c
	*(*int64)(unsafe.Add(a, _consts[166])) = e
	*(*int64)(unsafe.Add(a, _consts[167])) = d
	*(*int32)(unsafe.Add(a, _consts[168])) = c
	*(*int32)(unsafe.Add(a, _consts[169])) = c
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	*(*int64)(unsafe.Add(a, _consts[171])) = e
	*(*int64)(unsafe.Add(a, _consts[172])) = d
	*(*int32)(unsafe.Add(a, _consts[173])) = c
	*(*int64)(unsafe.Add(a, _consts[174])) = e
	*(*int64)(unsafe.Add(a, _consts[175])) = d
	*(*int64)(unsafe.Add(a, _consts[176])) = e
	*(*int64)(unsafe.Add(a, _consts[177])) = d
	*(*int32)(unsafe.Add(a, _consts[178])) = c
	*(*int32)(unsafe.Add(a, _consts[179])) = c
	*(*int32)(unsafe.Add(a, _consts[180])) = c
	*(*int32)(unsafe.Add(a, _consts[181])) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	O = 4676557204466171904
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = O
	Fn9405(m, b+1632, b+560, b+544, b+528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[182])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[183])) = bl
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	P = 4676592388838260736
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = P
	Fn9405(m, b+1632, b+512, b+496, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[184])) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[185])) = bn
	R = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = w
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	Fn9121(m, b+1632, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[186])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[187])) = bp
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	U = 4676721031698710528
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	Fn9405(m, b+1632, b+416, b+400, b+384)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[188])) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[189])) = br
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	W = 4676733126326616064
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	Fn9405(m, b+1632, b+368, b+352, b+336)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[190])) = -1
	*(*int64)(unsafe.Add(a, _consts[191])) = 2
	g = 0
	*(*int64)(unsafe.Add(a, _consts[192])) = g
	*(*int64)(unsafe.Add(a, _consts[193])) = 72
	*(*int64)(unsafe.Add(a, _consts[194])) = 4701759436903940096
	*(*int64)(unsafe.Add(a, _consts[195])) = g
	*(*int64)(unsafe.Add(a, _consts[196])) = g
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[197])) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[198])) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int32)(unsafe.Add(a, _consts[199])) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	Z = 4678460459093852160
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	Fn9405(m, b+1632, b+320, b+304, b+288)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	z = 195
	*(*int64)(unsafe.Add(a, _consts[200])) = z
	h = 0
	*(*int64)(unsafe.Add(a, _consts[201])) = h
	*(*int64)(unsafe.Add(a, _consts[202])) = z
	*(*int64)(unsafe.Add(a, _consts[203])) = h
	*(*int64)(unsafe.Add(a, _consts[204])) = 1
	*(*int64)(unsafe.Add(a, _consts[205])) = h
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[206])) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[207])) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int32)(unsafe.Add(a, _consts[208])) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	aa = 4679291140128636928
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aa
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	Fn9405(m, b+1632, b+272, b+256, b+240)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	by = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[209])) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[210])) = bz
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = r
	ab = 4679299386465845248
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn9405(m, b+1632, b+224, b+208, b+192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[211])) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[212])) = bB
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	ad = 4679308732314681344
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	Fn9405(m, b+1632, b+176, b+160, b+144)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[213])) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[214])) = bD
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	af = 4679311481093750784
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9405(m, b+1632, b+128, b+112, b+96)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 0
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[215])) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[216])) = bF
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	ah = 4679314229872820224
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	Fn9405(m, b+1632, b+80, b+64, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[217])) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[218])) = bH
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	aj = 4679316978651889664
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn9405(m, b+1632, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[219])) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[220])) = bJ
	aV = 8
	A = 195
	*(*int64)(unsafe.Add(a, _consts[221])) = A
	*(*int64)(unsafe.Add(a, _consts[222])) = 4696668234210869248
	B = 7
	*(*int64)(unsafe.Add(a, _consts[223])) = B
	x = 0
	*(*int64)(unsafe.Add(a, _consts[224])) = x
	*(*int64)(unsafe.Add(a, _consts[225])) = B
	*(*int64)(unsafe.Add(a, _consts[226])) = x
	*(*int64)(unsafe.Add(a, _consts[227])) = B
	*(*int64)(unsafe.Add(a, _consts[228])) = x
	*(*int64)(unsafe.Add(a, _consts[229])) = B
	*(*int64)(unsafe.Add(a, _consts[230])) = x
	*(*int64)(unsafe.Add(a, _consts[231])) = x
	*(*int64)(unsafe.Add(a, _consts[232])) = x
	*(*int64)(unsafe.Add(a, _consts[233])) = A
	*(*int64)(unsafe.Add(a, _consts[234])) = 4696668852686159872
	*(*int64)(unsafe.Add(a, _consts[235])) = A
	*(*int64)(unsafe.Add(a, _consts[236])) = 4696670158356217856
	*(*int64)(unsafe.Add(a, _consts[237])) = A
	*(*int64)(unsafe.Add(a, _consts[238])) = 4696761486540800000
	Fn9798(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9756(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn9757(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn9758(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9759(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9760(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn9761(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9762(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn9763(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn9764(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9765(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn8683(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn1839(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9171(m, b+1632)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = b + 3696
		return
	}
a:
	return
}
