package p169

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p168"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, b, aD, aE, d, aF, aG, aH, q, k, r, s, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, e, t, a3, u, a4, v, w, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, f, bj, x, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, l, g, bB, y, bC, z int32
	var A, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, B, b1, C, b2 int32
	var c, b3, b4, b5, b6, b7, b8, D, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, cj, ck, cl, h, cm, cn, co, cp, cq, cr, E, cs, ct, F int64
	var cu, cv, cw, cx, cy, cz, G, H, cA, cB, cC, cD, cE, cF, I, J int64
	var cG, cH, n, cI, K, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, L, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, i, c5, c6, c7 int64
	var c8, c9, da, db, dc, N, dd, de, df, dg, dh, di, O, P, dj, dk int64
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, Q, R, dv, dw, dx, S int64
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, T, U, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, V, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, W, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, j, ec, ed, ee int64
	var ef, eg, eh, X, ei, ej, o, ek, el, em, en, eo, ep, eq, Y, Z int64
	var er, es, et, eu, ev, ew, aa, ab, ex, ey, p, ez, ac, eA, eB, eC int64
	var eD, eE, ad, ae, eF, eG, af, eH, eI, eJ, eK, ag, ah, eL, eM, ai int64
	var eN, eO, aj int64
	var ak, al, eP, eQ, am, an, eR, ao, ap, eS, aq, ar, eT, eU, as, at float64
	var au, av, eV, eW, aw, ax, eX, ay, az, aA, aB float64
	aC = m.G0
	b = aC - 3760
	m.G0 = b
	if 33030144 <= uint32(b+1712) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aD-(b+1712)) < 131073 {
		goto i
	}
	Fn8678(m, b+1712)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	d = Fn10114(m, l1, 2)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b4
	Fn10157(m, b+1696, b+1296, 104480, 4291656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b8
	Fn9881(m, b+1504, b+1280, b+1264)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(D+-1) {
		goto t
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto j
	}
k:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cN
	Fn10157(m, b+1664, b+944, 101432, 4293744)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	Fn9881(m, b+1440, b+928, b+912)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(L+-1) {
		goto u
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto l
	}
m:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	Fn10157(m, b+1648, b+528, 101584, 4294608)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dO
	Fn9881(m, b+1376, b+512, b+496)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(V+-1) {
		goto v
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto n
	}
c:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	Fn10157(m, b+1472, b+112, 101584, 4295544)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eG
	Fn9881(m, b+1328, b+96, b+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(af+-1) {
		goto w
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto e
	}
d:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	b1 = *(*int32)(unsafe.Add(a, uint32(B+d)))
	C = B + b1
	b2 = 2
	*(*uint8)(unsafe.Add(a, uint32(C)+112)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(C)+104)) = 4607182418800017408
b:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = b + 3760
	return
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + d
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(r)
	s = q + r
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(s)+64)))
	eP = *(*float64)(unsafe.Add(a, uint32(s)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cd
	Fn10157(m, b+1632, b+1232, 214592, 4291728)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if aJ != 9 {
		goto x
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cf
	Fn8799(m, b+1616, b+1200)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
y:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cl
	Fn10157(m, b+1584, b+1184, 214592, 4291872)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cr
	Fn9876(m, b+1680, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = eQ
	E = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ct
	Fn10157(m, b+1664, b+1104, 128032, 4291944)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(F+-1) {
		goto A
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto f
	}
o:
	I = 4684288695354785792
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = J
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = J
	Fn9900(m, b+1472, b+1008, b+992)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cI
	if n == 0 {
		goto p
	}
	if n != 7 {
		goto B
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(eR) == 0 {
		goto p
	}
B:
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = Fn10113(m, aV+3944, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aW)
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = K
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cL
	Fn9892(m, b+1472, b+976, b+960)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
t:
	if D == 0 {
		goto k
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ca
	aH = Fn10003(m, b+1248)
	a = m.M
	if aH == 0 {
		goto k
	}
	goto j
x:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ch
	Fn10157(m, b+1616, b+1216, 46288, 4291800)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto y
p:
	Fn10017(m, 42, 97192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cz
	Fn10157(m, b+1472, b+1072, 214592, 4292016)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = G
	Fn10157(m, b+1472, b+1056, 128032, 4292088)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cB
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if aS == 0 {
		goto C
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cF
	Fn9166(m, b+1600, b+1040, 128032, b+1024, 4292160, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto o
A:
	if F == 0 {
		goto f
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cv
	aP = Fn10003(m, b+1088)
	a = m.M
	if aP != 0 {
		goto o
	}
	goto f
l:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	t = e + d
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	u = e + a3
	a4 = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+112)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(u)+104)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(v)
	w = e + v
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(w)+64)))
	eS = *(*float64)(unsafe.Add(a, uint32(w)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cW
	Fn10157(m, b+1616, b+880, 214592, 4293816)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if a6 != 9 {
		goto D
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	Fn8799(m, b+1600, b+848)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
E:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c4
	Fn10157(m, b+1552, b+832, 214592, 4293960)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	Fn9876(m, b+1568, b+816, b+800, b+784, b+768)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dc
	Fn10157(m, b+1648, b+752, 128032, 4294032)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(N+-1) {
		goto F
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto g
	}
q:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ds
	Fn10157(m, b+1632, b+656, 214592, 4294320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = du
	Fn10157(m, b+1472, b+640, 128032, 4294392)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Q
	Fn9120(m, b+1472, 2)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dw
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	f = e + base.I32_trunc_sat_f64_u(eT)
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = eU
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dx)
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bj)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if x != 0 {
		goto G
	}
	bk = Fn10115(m, 473704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bk)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dA
	Fn9394(m, b+1472, b+624, 2290632, b+608)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
H:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if bm == 0 {
		goto I
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dE
	Fn9166(m, b+1472, b+592, 473592, b+576, 4294464, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dG
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if bo == 0 {
		goto J
	}
	T = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = T
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = U
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	Fn9166(m, b+1472, b+560, 431200, b+544, 4294536, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
u:
	if L == 0 {
		goto m
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cT
	a2 = Fn10003(m, b+896)
	a = m.M
	if a2 == 0 {
		goto m
	}
	goto l
D:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c0
	Fn10157(m, b+1600, b+864, 46288, 4293888)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto E
J:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = di
	Fn10157(m, b+1472, b+720, 214592, 4294104)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	Fn10157(m, b+1472, b+704, 128032, 4294176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dk
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bf == 0 {
		goto K
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = do
	Fn9166(m, b+1584, b+688, 128032, b+672, 4294248, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto q
F:
	if N == 0 {
		goto g
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	bc = Fn10003(m, b+736)
	a = m.M
	if bc != 0 {
		goto q
	}
	goto g
G:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto H
n:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dS
	Fn10157(m, b+1632, b+464, 214592, 4294680)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bx != 9 {
		goto L
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dU
	Fn8799(m, b+1616, b+432)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
M:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(W+-1) {
		goto N
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != 1 {
		goto c
	}
O:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	g = l + d
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	y = l + bB
	bC = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+112)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(y)+104)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(z)
	A = l + z
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(A)+64)))
	eV = *(*float64)(unsafe.Add(a, uint32(A)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d3
	Fn10157(m, b+1600, b+400, 214592, 4294824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bE != 9 {
		goto P
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	Fn8799(m, b+1584, b+368)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
Q:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eb
	Fn10157(m, b+1520, b+352, 214592, 4294968)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eh
	Fn9876(m, b+1536, b+336, b+320, b+304, b+288)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = eW
	X = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto R
	}
	Fn10056(m, d)
	a = m.M
R:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ej
	Fn10157(m, b+1472, b+272, 128032, 4295040)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = o
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ek
	if 1 < uint64(o+-1) {
		goto S
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto h
	}
r:
	aa = 4684288695354785792
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ab
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn9900(m, b+1472, b+176, b+160)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ez
	if p == 0 {
		goto s
	}
	if p != 7 {
		goto T
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(eX) == 0 {
		goto s
	}
T:
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bR = Fn10113(m, bQ+3948, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bR)
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eC
	Fn9892(m, b+1472, b+144, b+128)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
v:
	if V == 0 {
		goto c
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dQ
	bv = Fn10003(m, b+480)
	a = m.M
	if bv == 0 {
		goto c
	}
	goto n
L:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dW
	Fn10157(m, b+1472, b+448, 46288, 4294752)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dY
	goto M
N:
	if W == 0 {
		goto c
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d0
	bA = Fn10003(m, b+416)
	a = m.M
	if bA == 0 {
		goto c
	}
	goto O
P:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d7
	Fn10157(m, b+1584, b+384, 46288, 4294896)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto Q
s:
	Fn10017(m, 42, 97192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eq
	Fn10157(m, b+1472, b+240, 214592, 4295112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	Fn10157(m, b+1472, b+224, 128032, 4295184)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = es
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1624))
	if bN == 0 {
		goto U
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ew
	Fn9166(m, b+1552, b+208, 128032, b+192, 4295256, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto r
S:
	if o == 0 {
		goto h
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = em
	bK = Fn10003(m, b+256)
	a = m.M
	if bK != 0 {
		goto r
	}
	goto h
e:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	Fn10157(m, b+1472, b+48, 101488, 4295616)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	Fn9881(m, b+1312, b+32, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(ai+-1) {
		goto V
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto d
	}
	goto b
w:
	if af == 0 {
		goto e
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eI
	bX = Fn10003(m, b+64)
	a = m.M
	if bX != 0 {
		goto d
	}
	goto e
V:
	if ai == 0 {
		goto b
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = eO
	b0 = Fn10003(m, b)
	a = m.M
	if b0 == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1446(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aS, a, aT, aU, e, g, aV, x, aW, p, aX, y, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, z, bb, A, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, B, bn, C, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, D, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK int32
	var c, E, bL, q, F, G, H, I, bM, bN, bO, bP, h, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, J, b0, b1, K, L, r, s, b2, b3 int64
	var b4, b5, b6, b7, N, O, P, Q, b8, b9, ca, cb, i, cc, cd, ce int64
	var cf, cg, ch, ci, cj, R, ck, cl, S, cm, f, T, cn, co, cp, cq int64
	var cr, cs, ct, cu, j, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, U int64
	var cF, cG, cH, cI, V, W, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, k, cX, cY, cZ, c0, c1, c2, c3, c4, l, c5, X int64
	var Y, t, u, c6, c7, c8, c9, n, da, db, dc, dd, de, df, dg, dh int64
	var Z, di, dj, aa, ab, v, w, dk, dl, dm, dn, do, dp, ac, ad, dq int64
	var dr, ds, dt, du, dv, o, dw, dx, dy, dz, dA, dB, ae, af, ag, ah int64
	var ai, aj, dC, dD, dE, dF, ak, al, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var am, dO, dP, an, ao, ap, aq, ar, as, dQ, dR, dS, dT, dU, dV, at int64
	var au, av, aw, dW, dX, dY, dZ, ax, ay, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, az, aA, aB, aC, aD, aE, aF, d, aG, aH int64
	var eb, ec, aI, aJ, aK, aL, ed, ee, aM, aN, ef, aO, aP, eg, aQ, aR float64
	aS = m.G0
	a = aS - 3984
	m.G0 = a
	if 33030144 <= uint32(a+1936) {
		goto f
	}
	aT = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aT-(a+1936)) < 131073 {
		goto f
	}
	Fn8678(m, a+1936)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	g = e + l1
	E = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	eb = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = E
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bL
	Fn10157(m, a+1904, a+1360, 149184, 5597448)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if q == 0 {
		goto g
	}
	ec = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	x = base.I32_trunc_sat_f64_u(ec)
	if q != 7 {
		goto y
	}
	if x == 0 {
		goto g
	}
y:
	aW = 0
	p = *(*int32)(unsafe.Add(b, _consts[2]))
	aX = Fn10113(m, p+6273, aW)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = base.F64_convert_i32_u(aX)
	y = base.I32_wrap_i64(q)
	if y == 81 {
		goto z
	}
	if y != 72 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(b, uint32(e+x)+12))
	if aY == 0 {
		goto B
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = F
	Fn10157(m, a+1824, a+1200, 269488, 5597664)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = H
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bP
	Fn9870(m, a+1856, a+1184, a+1168, a+1152)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
C:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bX
h:
	R = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	if 1 < uint64(R+-1) {
		goto D
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto i
	}
j:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(b, uint32(l0))) = aH
E:
	m.G0 = a + 3984
	return
a:
	return
k:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cj
	goto h
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = i
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = i
	Fn9051(m, a+1712, a+1248, a+1232, a+1216)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ch
	goto k
g:
	Fn10017(m, 42, 97192)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = N
	Fn10157(m, a+1792, a+1088, 269488, 6305568)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = P
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cb
	Fn9870(m, a+1872, a+1072, a+1056, a+1040)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
z:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bZ
	Fn8778(m, a+1680, a+1344)
	b = m.M
	J = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if 1 < uint64(J+-1) {
		goto F
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto l
	}
	goto b
B:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = h
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = h
	Fn9187(m, a+1712, a+1136, a+1120, a+1104)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bV
	goto C
l:
	K = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = K
	Fn10157(m, a+1712, a+1312, 269488, 5597736)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b5
	Fn9870(m, a+1712, a+1296, a+1280, a+1264)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = b7
	goto k
F:
	if J == 0 {
		goto b
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b1
	a2 = Fn10003(m, a+1328)
	b = m.M
	if a2 == 0 {
		goto b
	}
	goto l
i:
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 37
	ed = *(*float64)(unsafe.Add(b, uint32(g)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = ed
	S = int64(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = S
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cm
	Fn10157(m, a+1712, a+1008, 149184, 5597808)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = f
	T = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = T
	if f == 0 {
		goto m
	}
	ee = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	z = base.I32_trunc_sat_f64_u(ee)
	if f != 7 {
		goto G
	}
	if z == 0 {
		goto m
	}
G:
	bb = Fn10113(m, p+6274, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(bb)
	A = base.I32_wrap_i64(f)
	if A == 81 {
		goto H
	}
	if A != 72 {
		goto I
	}
	bc = *(*int32)(unsafe.Add(b, uint32(e+z)+12))
	if bc == 0 {
		goto J
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = co
	Fn10157(m, a+1744, a+848, 97256, 5598024)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cu
	Fn9870(m, a+1760, a+832, a+816, a+800)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
K:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cC
n:
	l = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = l
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c5
	if l == 0 {
		goto o
	}
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	B = base.I32_trunc_sat_f64_u(ef)
	if l != 7 {
		goto L
	}
	if B == 0 {
		goto o
	}
L:
	bn = Fn10113(m, p+6275, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(bn)
	C = base.I32_wrap_i64(l)
	if C == 81 {
		goto M
	}
	if C != 72 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(b, uint32(e+B)+12))
	if bo == 0 {
		goto O
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = X
	Fn10157(m, a+1712, a+528, 97256, 5598240)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = t
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c9
	Fn9870(m, a+1808, a+512, a+496, a+480)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
P:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = df
p:
	D = *(*int32)(unsafe.Add(b, uint32(a)+1832))
	if D == 81 {
		goto Q
	}
	if D != 72 {
		goto R
	}
	eg = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	bz = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(eg))+12))
	if bz == 0 {
		goto S
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ae
	Fn10157(m, a+1712, a+224, 97264, 5598384)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ah
	ai = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ag
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dD
	Fn9870(m, a+1712, a+208, a+192, a+176)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dF
T:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dL
q:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	if d6&4294967167 != 67 {
		goto U
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d8
r:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = 4694733849660227584
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = 4694635237211111424
	Fn10143(m, a+1712, 3, a+1424)
	b = m.M
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aD
	aE = 4680774381314506752
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aF
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d
	aG = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aD
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	Fn9511(m, l0, a+48, a+32, a+16, a)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto E
D:
	if R == 0 {
		goto j
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cl
	a9 = Fn10003(m, a+1024)
	b = m.M
	if a9 == 0 {
		goto j
	}
	goto i
s:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c4
	goto n
c:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = k
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = k
	Fn9106(m, a+1712, a+896, a+880, a+864)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c2
	goto s
m:
	Fn10017(m, 42, 97192)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cQ
	Fn10157(m, a+1728, a+736, 97256, 6305640)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cW
	Fn9870(m, a+1776, a+720, a+704, a+688)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto n
H:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cE
	Fn8778(m, a+1632, a+992)
	b = m.M
	U = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if 1 < uint64(U+-1) {
		goto V
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto t
	}
	goto c
J:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = j
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = j
	Fn8733(m, a+1712, a+784, a+768, a+752)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cA
	goto K
t:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cI
	Fn10157(m, a+1712, a+960, 97256, 5598096)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = V
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cM
	Fn9870(m, a+1712, a+944, a+928, a+912)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = cO
	goto s
V:
	if U == 0 {
		goto c
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cG
	bg = Fn10003(m, a+976)
	b = m.M
	if bg == 0 {
		goto c
	}
	goto t
u:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dB
	goto p
d:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = o
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = o
	Fn9106(m, a+1808, a+576, a+560, a+544)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto u
o:
	Fn10017(m, 42, 97192)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dp
	Fn10157(m, a+1712, a+416, 97256, 6305712)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ac
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dt
	Fn9870(m, a+1712, a+400, a+384, a+368)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dv
	goto p
M:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dh
	Fn8778(m, a+1584, a+672)
	b = m.M
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if 1 < uint64(Z+-1) {
		goto W
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto v
	}
	goto d
O:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = n
	da = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	Fn8733(m, a+1808, a+464, a+448, a+432)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto P
v:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aa
	Fn10157(m, a+1712, a+640, 97256, 5598312)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = v
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dn
	Fn9870(m, a+1808, a+624, a+608, a+592)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto u
W:
	if Z == 0 {
		goto d
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dj
	bs = Fn10003(m, a+656)
	b = m.M
	if bs == 0 {
		goto d
	}
	goto v
w:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = d5
	goto q
e:
	ax = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ay
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ay
	Fn9179(m, a+1712, a+256, a+240)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = d3
	goto w
R:
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dV
	Fn10157(m, a+1712, a+128, 97264, 6305784)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = au
	av = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = at
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dX
	Fn9870(m, a+1712, a+112, a+96, a+80)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dZ
	goto q
Q:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dN
	Fn8778(m, a+1520, a+352)
	b = m.M
	am = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if 1 < uint64(am+-1) {
		goto X
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto x
	}
	goto e
S:
	ak = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = al
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = al
	Fn9192(m, a+1712, a+160, a+144)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dJ
	goto T
x:
	an = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = an
	Fn10157(m, a+1712, a+320, 97264, 5598456)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aq
	ar = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ap
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dR
	Fn9870(m, a+1712, a+304, a+288, a+272)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = dT
	goto w
X:
	if am == 0 {
		goto e
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dP
	bD = Fn10003(m, a+336)
	b = m.M
	if bD == 0 {
		goto e
	}
	goto x
U:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ea
	Fn9072(m, a+1712, a+64)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bm, b, bn, bo, bp, bq, br, bs, bt, F, bu, bv, bw, bx, by, G int32
	var c, e, bz, f, v, bA, H, I, J, bB, bC, bD, bE, K, g, bF int32
	var h, w, bG, L, N, O, bH, bI, bJ, bK, P, i, bL, j, x, bM int32
	var Q, R, S, bN, bO, bP, T, k, bQ, l, y, bR, U, V, W, bS int32
	var bT, bU, X, n, bV, o, z, bW, Y, Z, aa, bX, bY, ab, p, bZ int32
	var q, A, b0, ac, ad, ae, b1, b2, af, r, b3, s, B, b4, ag, ah int32
	var ai, b5, b6, aj, b7, b8, b9, ca, ak, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, al, t, cq, u, C, cr, am, an int32
	var ao, cs, ct, ap, cu, cv int32
	var d, aq, ar, cw, cx, as, cy, cz, at, au, cA, cB, av, cC, cD, cE int64
	var aw, ax, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ay, cP, cQ, cR int64
	var cS, az, aA, cT, cU, aB, cV, cW, cX, cY, cZ, c0, aC, aD, c1, c2 int64
	var aE, aF, aG, c3, c4, c5, c6, c7, c8, c9, da, aH, aI, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, aJ, aK, aL, aM, dl, dm, aN, dn, do int64
	var dp, dq, dr, ds, dt, du, aO, aP, aQ, aR, dv, dw, dx, dy, dz, dA int64
	var dB, dC, aS, aT, dD, dE, aU, dF, dG, dH, dI, D, E, dJ, dK, dL int64
	var dM, dN, dO, aV, dP, dQ, dR, aW, aX, dS, dT, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, aY, d4, d5, d6, aZ, a0, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, a1, en, eo, ep, a2 int64
	var eq, er, es, et, eu, ev, ew, a3, a4, a5, a6, a7, a8, ex, ey, ez int64
	var eA, eB, eC, eD, eE, a9, ba, bb, eF, bc, bd, eG, eH, eI, eJ, eK int64
	var eL, eM, eN int64
	var be, bf, eO, eP, eQ, bg, bh, eR, eS, bi, eT, eU, eV, eW, bj, bk float64
	var eX, eY, eZ, e0, bl, e1, e2, e3, e4, e5, e6, e7, e8, e9 float64
	bm = m.G0
	b = bm - 3744
	m.G0 = b
	if 33030144 <= uint32(b+1680) {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+1680)) < 131073 {
		goto e
	}
	Fn8678(m, b+1680)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aq
	ar = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ar
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ar
	Fn9906(m, b+1488, b+1232, b+1216)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(as+-1) {
		goto w
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto f
	}
g:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ay
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cP == 7 {
		goto x
	}
	e = G
y:
	if e == 0 {
		f = G
		goto z
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bz
z:
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[4])))
	if int32(uint32(v)>>16) != f {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + bA
	I = v & 65535
	J = I << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cQ
	eQ = *(*float64)(unsafe.Add(a, uint32(H+J+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eQ
A:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	Fn10157(m, b+1648, b+1008, 97528, 3568416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cU
	Fn1472(m, b+3728, b+992)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	if 1 < uint64(aB+-1) {
		goto B
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto i
	}
b:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dg
	T = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto C
	}
	k = T
D:
	if k == 0 {
		l = T
		goto E
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bQ
E:
	if l == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[5])))
	if int32(uint32(y)>>16) != l {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	U = c + bR
	V = y & 65535
	W = V << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = di
	eW = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eW
F:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aL
	aM = 4638813169307877376
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dl
	Fn9870(m, b+1376, b+800, b+784, b+768)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(aN+-1) {
		goto G
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto k
	}
l:
	ak = c + l1
	e4 = *(*float64)(unsafe.Add(a, uint32(ak)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = e4
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d4
	Fn10157(m, b+1536, b+384, 376, 3569064)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d6
	Fn8763(m, b+1280, b+368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aZ
	a0 = 4688513706223468544
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ea
	Fn9218(m, b+1520, b+352, b+336, b+320)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eg
	Fn9870(m, b+1600, b+304, b+288, b+272)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
H:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ei
	Fn10157(m, b+1664, b+256, 148536, 3569136)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ek
	cg = Fn10129(m, b+240, 97528, 4)
	a = m.M
	if cg == 0 {
		goto c
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = em
	Fn10157(m, b+3728, b+224, 146936, 3569208)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a1
	en = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = en
	if base.I32_wrap_i64(a1) != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ci = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(e5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(ci)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4607182418800017408
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = a2
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if eq != a2 {
		goto K
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_gt(e6, float64(1)) != 0 {
		goto m
	}
c:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
d:
	m.G0 = b + 3744
	return
a:
	return
f:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br == 0 {
		goto L
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = at
	au = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = au
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = at
	Fn9166(m, b+1664, b+1184, 148536, b+1168, 3568200, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(l1)
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	F = bt + l1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	eO = *(*float64)(unsafe.Add(a, uint32(F)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cC
	Fn10157(m, b+1632, b+1152, 376, 3568272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cE
	Fn8763(m, b+1440, b+1136)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aw
	ax = 4688513706223468544
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aw
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cI
	Fn9218(m, b+1616, b+1120, b+1104, b+1088)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cO
	Fn9870(m, l0, b+1072, b+1056, b+1040)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
w:
	if as == 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cz
	bq = Fn10003(m, b+1200)
	a = m.M
	if bq == 0 {
		goto g
	}
	goto f
L:
	Fn10017(m, 42, 96824)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e = base.I32_trunc_sat_f64_u(eP)
	goto y
h:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cS
	Fn9162(m, b+3728, b+1024, 245536, 3568344)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto A
i:
	K = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cX == 7 {
		goto M
	}
	g = K
N:
	if g == 0 {
		h = K
		goto O
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bF
O:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(w)>>16) != h {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + bG
	N = w & 65535
	O = N << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cY
	eS = *(*float64)(unsafe.Add(a, uint32(L+O+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eS
P:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aC
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c2
	Fn9881(m, b+1408, b+944, b+928)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if aE != 1 {
		goto Q
	}
	if base.F64_ne(bi, float64(61)) != 0 {
		goto b
	}
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ == 0 {
		goto S
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aF
	aG = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aG
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aF
	Fn9166(m, b+1632, b+912, 148536, b+896, 3568560, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c6
	P = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto T
	}
	i = P
U:
	if i == 0 {
		j = P
		goto V
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bL
V:
	if j == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[7])))
	if int32(uint32(x)>>16) != j {
		goto o
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + bM
	R = x & 65535
	S = R << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c8
	eU = *(*float64)(unsafe.Add(a, uint32(Q+S+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eU
W:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = de
	Fn9870(m, l0, b+864, b+848, b+832)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto d
B:
	if aB == 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cW
	bE = Fn10003(m, b+976)
	a = m.M
	if bE == 0 {
		goto b
	}
	goto i
M:
	g = base.I32_trunc_sat_f64_u(eR)
	goto N
n:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c0
	Fn9162(m, b+3728, b+960, 264792, 3568488)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto P
Q:
	if base.I32_wrap_i64(aE) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bi) != 61 {
		goto b
	}
	goto R
S:
	Fn10017(m, 42, 96824)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	i = base.I32_trunc_sat_f64_u(eT)
	goto U
o:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = da
	Fn9162(m, b+3728, b+880, 308104, 3568632)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto W
C:
	k = base.I32_trunc_sat_f64_u(eV)
	goto D
j:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dk
	Fn9162(m, b+3728, b+816, 267832, 3568704)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto F
k:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dq
	X = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto X
	}
	n = X
Y:
	if n == 0 {
		o = X
		goto Z
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bV
Z:
	if o == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(z)>>16) != o {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Y = c + bW
	Z = z & 65535
	aa = Z << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ds
	eY = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eY
aa:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aR
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dx
	Fn9876(m, b+1584, b+720, b+704, b+688, b+672)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto ab
	}
	p = ab
ac:
	if p == 0 {
		q = ab
		goto ad
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bZ
ad:
	if q == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[9])))
	if int32(uint32(A)>>16) != q {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ac = c + b0
	ad = A & 65535
	ae = ad << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dA
	e0 = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = e0
ae:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dE
	Fn9881(m, b+1328, b+640, b+624)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if aU != 1 {
		goto af
	}
	if base.F64_eq(bl, float64(61)) != 0 {
		goto r
	}
s:
	aj = c + l1
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	e3 = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aV
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dP
	Fn10157(m, b+1520, b+608, 376, 3568992)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dR
	Fn8763(m, b+1312, b+592)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	aX = 4688832702034477056
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dV
	Fn9218(m, b+1504, b+576, b+560, b+544)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d3
	Fn9876(m, b+1600, b+528, b+512, b+496, b+480)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto H
G:
	if aN == 0 {
		goto l
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = do
	bU = Fn10003(m, b+752)
	a = m.M
	if bU == 0 {
		goto l
	}
	goto k
X:
	n = base.I32_trunc_sat_f64_u(eX)
	goto Y
p:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
	Fn9162(m, b+3728, b+736, 295528, 3568776)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto aa
ab:
	p = base.I32_trunc_sat_f64_u(eZ)
	goto ac
q:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dC
	Fn9162(m, b+3728, b+656, 264792, 3568848)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ae
r:
	af = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dF == 7 {
		goto ag
	}
	r = af
ah:
	if r == 0 {
		s = af
		goto ai
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b3
ai:
	if s == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[10])))
	if int32(uint32(B)>>16) != s {
		goto t
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + b4
	ah = B & 65535
	ai = ah << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dG
	e2 = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = e2
aj:
	D = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dO
	Fn9876(m, l0, b+448, b+432, b+416, b+400)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto d
af:
	if base.I32_wrap_i64(aU) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(bl) != 61 {
		goto s
	}
	goto r
ag:
	r = base.I32_trunc_sat_f64_u(e1)
	goto ah
t:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	Fn9162(m, b+3728, b+464, 308104, 3568920)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aj
I:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ep
	Fn9872(m, b+1632, b+208)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto J
m:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ew
	Fn10157(m, b+3728, b+160, 146936, 3569280)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a3
	Fn9878(m, b+3728, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	Fn10157(m, b+1616, b+112, 97528, 3569352)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	cp = Fn10129(m, b+96, 104536, 22)
	a = m.M
	if cp == 0 {
		goto c
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eA
	al = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eB == 7 {
		goto ak
	}
	t = al
al:
	if t == 0 {
		u = al
		goto am
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cq
am:
	if u == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[11])))
	if int32(uint32(C)>>16) != u {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	am = c + cr
	an = C & 65535
	ao = an << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eC
	e8 = *(*float64)(unsafe.Add(a, uint32(am+ao+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = e8
v:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a9
	ct = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	ap = c + ct
	e9 = *(*float64)(unsafe.Add(a, uint32(ap)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = e9
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eF
	Fn10157(m, b+3728, b+64, 302896, 3569496)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bd
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eI
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eL
	Fn9876(m, b+3728, b+48, b+32, b+16, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto c
K:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eu
	ck = Fn10149(m, b+192, b+176)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 1 {
		goto c
	}
	goto m
ak:
	t = base.I32_trunc_sat_f64_u(e7)
	goto al
u:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eE
	Fn9162(m, b+3728, b+80, 245448, 3569424)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, c, P, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var Q, e, bC, f, x, bD, R, S, T, bE, bF, bG, bH, U, g, bI int32
	var h, y, bJ, V, W, X, bK, bL, bM, bN, z, Y, bO, bP, bQ, Z int32
	var i, bR, j, A, bS, aa, ab, ac, bT, bU, ad, k, bV, l, B, bW int32
	var ae, af, ag, bX, bY, bZ, b0, b1, b2, ah, n, b3, o, C, b4, ai int32
	var aj, ak, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, al, p, cf, q int32
	var D, cg, am, an, ao, ch, ci, cj, ap, r, ck, s, E, cl, aq, ar int32
	var as, cm, cn, t, u, at, co, au, v, cp, w, F, cq, av, aw, ax int32
	var cr, cs, ct, cu, cv, cw int32
	var d, ay, cx, cy, cz, az, aA, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, aB, cM, cN, aC, aD, cO, cP, aE, cQ, cR, aF, aG, cS int64
	var cT, aH, cU, cV, cW, cX, cY, cZ, c0, c1, aI, aJ, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, G, H, aK, aL, dg, dh int64
	var aM, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, aN, aO, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, I, J, aP int64
	var aQ, dI, dJ, dK, dL, dM, dN, aR, aS, dO, dP, aT, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, aU, aV, dY, dZ, d0, d1, d2, d3, aW, d4, d5, aX int64
	var d6, d7, aY, aZ, a0, a1, d8, d9, ea, eb, ec, ed, a2, a3, a4, a5 int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var K, L, a6, a7, eu, ev, ew, ex, ey, ez, eA, eB, a8, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, N, O, a9, ba, eN, eO, bb, eP int64
	var eQ, bc int64
	var eR, bd, be, bf, bg, bh, bi, eS, eT, eU, eV, bj, bk, eW, eX, eY float64
	var eZ, bl, bm, e0, e1, e2, e3, e4, e5, e6, e7, e8, bn, bo float64
	bp = m.G0
	b = bp - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1664)) < 131073 {
		goto f
	}
	Fn8678(m, b+1664)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	P = c + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	eR = *(*float64)(unsafe.Add(a, uint32(P)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ay
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cx
	Fn10157(m, b+1616, b+1104, 376, 3204816)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	Fn8763(m, b+1392, b+1088)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = az
	aA = 4688562771929858048
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = az
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cD
	Fn9218(m, b+1600, b+1072, b+1056, b+1040)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
	Fn9870(m, b+1360, b+1024, b+1008, b+992)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cL
	Fn10157(m, b+1648, b+976, 145296, 3204888)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aB+-1) {
		goto t
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto g
	}
b:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = db
	U = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dc == 7 {
		goto u
	}
	g = U
v:
	if g == 0 {
		h = U
		goto w
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bI
w:
	if h == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(y)>>16) != h {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	V = c + bJ
	W = y & 65535
	X = W << 3
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dd
	eV = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eV
x:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = G
	aK = 4637722453773123584
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	Fn9870(m, b+1280, b+752, b+736, b+720)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aM+-1) {
		goto y
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto i
	}
c:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 3712
	return
a:
	return
z:
	Fn10017(m, 42, 96824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aC
	aD = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aD
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	Fn9906(m, b+1344, b+944, b+928)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(aE+-1) {
		goto A
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto d
	}
e:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cX
	Q = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto B
	}
	e = Q
C:
	if e == 0 {
		f = Q
		goto D
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bC
D:
	if f == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[13])))
	if int32(uint32(x)>>16) != f {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	R = c + bD
	S = x & 65535
	T = S << 3
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cZ
	eT = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eT
E:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aI
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c3
	Fn9881(m, b+1360, b+832, b+816)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c5
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if bG == 0 {
		goto z
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c9
	Fn9166(m, b+1584, b+800, 145360, b+784, 3205032, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
t:
	if aB == 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cN
	bx = Fn10003(m, b+960)
	a = m.M
	if bx == 0 {
		goto b
	}
	goto g
d:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	aG = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aG
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aF
	Fn9906(m, b+1312, b+896, b+880)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aH+-1) {
		goto F
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto e
	}
	goto b
A:
	if aE == 0 {
		goto d
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cR
	bz = Fn10003(m, b+912)
	a = m.M
	if bz != 0 {
		goto e
	}
	goto d
F:
	if aH == 0 {
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cV
	bB = Fn10003(m, b+864)
	a = m.M
	if bB == 0 {
		goto b
	}
	goto e
B:
	e = base.I32_trunc_sat_f64_u(eS)
	goto C
j:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c1
	Fn9162(m, b+1360, b+848, 278400, 3204960)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto E
u:
	g = base.I32_trunc_sat_f64_u(eU)
	goto v
h:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = df
	Fn9162(m, b+1360, b+768, 267832, 3205104)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto x
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	Fn9907(m, b+1360, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dn
	z = 0
	Y = Fn10106(m, z, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+Y))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(Y)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if bO == z {
		goto G
	}
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dr
	Fn9166(m, b+1552, b+672, 124256, b+656, 3205176, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dt
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
k:
	Z = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if du == 7 {
		goto I
	}
	i = Z
J:
	if i == 0 {
		j = Z
		goto K
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bR
K:
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3205320+j<<2&28)))
	if int32(uint32(A)>>16) != j {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aa = c + bS
	ab = A & 65535
	ac = ab << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dv
	eX = *(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eX
L:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dz
	Fn9881(m, b+1536, b+624, b+608)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dD
	ad = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto M
	}
	k = ad
N:
	if k == 0 {
		l = ad
		goto O
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bV
O:
	if l == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+3205392+l<<2&28)))
	if int32(uint32(B)>>16) != l {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ae = c + bW
	af = B & 65535
	ag = af << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dF
	eZ = *(*float64)(unsafe.Add(a, uint32(ae+ag+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eZ
P:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = I
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aP
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dI
	Fn9870(m, b+1456, b+576, b+560, b+544)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bZ == 0 {
		goto Q
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dN
	Fn9166(m, b+1440, b+528, 111736, b+512, 3205464, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aR
	aS = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aS
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	Fn9906(m, b+1232, b+496, b+480)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(aT+-1) {
		goto R
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto n
	}
o:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if cb == 0 {
		goto H
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aW
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d5
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	Fn9166(m, b+1520, b+368, 127936, b+352, 3205680, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
S:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d7
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(e2))+12))
	if cd == 0 {
		goto T
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aY
	Fn10157(m, b+1360, b+336, 111680, 3205752)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a0
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d9
	al = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto U
	}
	p = al
V:
	if p == 0 {
		q = al
		goto W
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cf
W:
	if q == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3205824+q<<2&28)))
	if int32(uint32(D)>>16) != q {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	am = c + cg
	an = D & 65535
	ao = an << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eb
	e4 = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e4
X:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a4
	a5 = 4681550086767902720
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ee
	Fn9876(m, b+1408, b+304, b+288, b+272, b+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = en
	Fn9870(m, b+1504, b+240, b+224, b+208)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
Y:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eI
	au = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 7 {
		goto Z
	}
	v = au
aa:
	if v == 0 {
		w = au
		goto ab
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cp
ab:
	if w == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3205248+w<<2&28)))
	if int32(uint32(F)>>16) != w {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	av = c + cq
	aw = F & 65535
	ax = aw << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eK
	e8 = *(*float64)(unsafe.Add(a, uint32(av+ax+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e8
ac:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = N
	a9 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	Fn9870(m, b+1136, b+48, b+32, b+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(bb+-1) {
		goto ad
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) == 1 {
		goto k
	}
	goto c
y:
	if aM == 0 {
		goto c
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dj
	bM = Fn10003(m, b+704)
	a = m.M
	if bM == 0 {
		goto c
	}
	goto i
I:
	i = base.I32_trunc_sat_f64_u(eW)
	goto J
l:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dx
	Fn9162(m, b+1360, b+640, 244960, 3205320)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto L
M:
	k = base.I32_trunc_sat_f64_u(eY)
	goto N
m:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dH
	Fn9162(m, b+1360, b+592, 277784, 3205392)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto P
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dT
	ah = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto af
	}
	n = ah
ag:
	if n == 0 {
		o = ah
		goto ah
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b3
ah:
	if o == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+3205536+o<<2&28)))
	if int32(uint32(C)>>16) != o {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ai = c + b4
	aj = C & 65535
	ak = aj << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dV
	e1 = *(*float64)(unsafe.Add(a, uint32(ai+ak+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e1
ai:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	Fn9881(m, b+1488, b+432, b+416)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if b7 == 0 {
		goto ae
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	Fn9166(m, b+1472, b+400, 127936, b+384, 3205608, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto S
R:
	if aT == 0 {
		goto o
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dR
	b2 = Fn10003(m, b+464)
	a = m.M
	if b2 == 0 {
		goto o
	}
	goto n
af:
	n = base.I32_trunc_sat_f64_u(e0)
	goto ag
r:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dX
	Fn9162(m, b+1360, b+448, 278056, 3205536)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto ai
T:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ep
	ap = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eq == 7 {
		goto aj
	}
	r = ap
ak:
	if r == 0 {
		s = ap
		goto al
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ck
al:
	if s == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3205896+s<<2&28)))
	if int32(uint32(E)>>16) != s {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aq = c + cl
	ar = E & 65535
	as = ar << 3
	er = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = er
	e6 = *(*float64)(unsafe.Add(a, uint32(aq+as+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e6
am:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = K
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a6
	a7 = 4681550086767902720
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ex
	Fn9876(m, b+1360, b+176, b+160, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ez
	t = Fn10049(m, bQ, 72)
	a = m.M
	u = c + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eB
	Fn10109(m, t, at, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(t)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eE
	Fn9301(m, b+1360, b+96, b+80)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eG
	goto Y
U:
	p = base.I32_trunc_sat_f64_u(e3)
	goto V
p:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ed
	Fn9162(m, b+1360, b+320, 245008, 3205824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto X
aj:
	r = base.I32_trunc_sat_f64_u(e5)
	goto ak
s:
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = et
	Fn9162(m, b+1360, b+192, 245008, 3205896)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto am
Z:
	v = base.I32_trunc_sat_f64_u(e7)
	goto aa
q:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	Fn9162(m, b+1360, b+64, 264544, 3205248)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ac
ad:
	if bb == 0 {
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	ct = Fn10003(m, b)
	a = m.M
	if ct != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn2371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, d, e, f, F, G, H, I, J, K, L, N int32
	var O, g, h, l, P, Q, R, S, n, T, U, o, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	var c, p, q, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, r, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, i, aN, aO, aP, s, t, aQ, aR, aS, aT, aU int64
	var aV, j, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, u, a6, a7, a8 int64
	var a9, v, w, ba, bb, bc, bd, be, bf, bg, bh, x, y, bi, bj, bk int64
	var bl, bm, bn, k, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, z, A float64
	B = m.G0
	b = B - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+768)) < 131073 {
		goto d
	}
	Fn8678(m, b+768)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	E = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, E, 2)
	a = m.M
	f = d + e
	bw = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = bw
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	bx = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = bx
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ah
	Fn10157(m, b+736, b+560, 431136, 4037568)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aj
	Fn9880(m, b+752, b+544)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if H != 72 {
		goto k
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+752))
	I = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(by))+12))
	if I == 0 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = an
	Fn10157(m, b+704, b+448, 435512, 4037640)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ap
	Fn10157(m, b+688, b+432, 430584, 4037712)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	Fn9870(m, b+720, b+416, b+400, b+384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	i = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aN
	if i == 0 {
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+736))
	n = base.I32_trunc_sat_f64_u(bz)
	if i != 7 {
		goto m
	}
	if n == 0 {
		goto f
	}
m:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = Fn10113(m, T+3452, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(U)
	o = base.I32_wrap_i64(i)
	if o == 81 {
		goto n
	}
	if o != 72 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	if V == 0 {
		goto p
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	Fn10157(m, b+624, b+160, 129848, 4038072)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	Fn9870(m, b+624, b+144, b+128, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
q:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
g:
	m.G0 = b + 2816
	return
a:
	return
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aE
	Fn10157(m, b+672, b+528, 435512, 6227664)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	Fn10157(m, b+656, b+512, 430584, 6227736)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	Fn9870(m, b+624, b+496, b+480, b+464)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
l:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ax
	Fn10157(m, l0, b+368, 430584, 4037784)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	g = Fn10049(m, O, 72)
	a = m.M
	h = d + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = az
	Fn10109(m, g, l, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(g)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	Fn8742(m, b+720, b+336, b+320)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	goto g
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9052(m, b+624, b+208, b+192, b+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bt
	goto h
f:
	Fn10017(m, 42, 97192)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	Fn10157(m, b+624, b+48, 129848, 6227880)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn9870(m, b+624, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto g
n:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn8778(m, b+592, b+304)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(u+-1) {
		goto r
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+592))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto c
	}
	goto b
p:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn8724(m, b+624, b+96, b+80, b+64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	goto q
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	Fn10157(m, b+624, b+272, 129848, 4038144)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	ba = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	Fn9870(m, b+624, b+256, b+240, b+224)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	goto h
r:
	if u == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Z = Fn10003(m, b+288)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bG, b, bH, bI, af, c, i, bJ, j, F, bK, ag, ah, ai, bL, bM int32
	var aj, k, bN, l, G, bO, ak, al, am, bP, bQ, bR, bS, bT, bU, an int32
	var n, bV, o, H, bW, ao, ap, aq, bX, bY, bZ, ar, p, b0, q, I int32
	var b1, as, at, au, b2, b3, av, r, b4, s, J, b5, aw, ax, ay, b6 int32
	var b7, b8, az, t, b9, u, K, ca, aA, aB, aC, cb, cc, cd, ce, cf int32
	var cg, ch, ci, aD, v, cj, w, L, ck, aE, aF, aG, cl, cm, cn, co int32
	var cp, aH, x, cq, y, N, cr, aI, aJ, aK, cs, ct, cu, cv, aL, z int32
	var cw, A, O, cx, aM, aN, aO, cy, cz, cA, cB, aP, B, cC, C, P int32
	var cD, aQ, aR, aS, cE, cF, cG, cH, aT, D, cI, E, Q, cJ, aU, aV int32
	var aW, cK, cL int32
	var d, cM, cN, cO, cP, aX, aY, cQ, cR, cS, cT, cU, cV, aZ, a0, cW int64
	var cX, e, a1, a2, cY, cZ, a3, c0, c1, a4, a5, c2, c3, a6, c4, c5 int64
	var c6, c7, c8, c9, a7, a8, da, db, a9, dc, dd, de, df, dg, dh, di int64
	var dj, R, S, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, T, U, ba int64
	var bb, du, dv, dw, dx, dy, bc, f, dz, dA, dB, dC, dD, dE, V, W int64
	var bd, be, dF, dG, bf, dH, dI, bg, bh, dJ, dK, bi, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, X, Y, bj, bk, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bl, bm int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, Z, aa, bn, bo int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, ab, ac int64
	var bp, bq, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, ad, ae int64
	var br, bs, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, h, bt, bu, bv, bw, e1, e2, bx, by, e3, e4, e5 float64
	var e6, bz, bA, e7, g, e8, e9, bB, bC, bD, bE, fa, fb, fc, fd, fe float64
	var ff, bF, fg, fh, fi, fj float64
	bG = m.G0
	b = bG - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bH-(b+1328)) < 131073 {
		goto i
	}
	Fn8678(m, b+1328)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	af = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cM == 7 {
		goto z
	}
	i = af
A:
	if i == 0 {
		j = af
		goto B
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bJ
B:
	if j == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[15])))
	if int32(uint32(F)>>16) != j {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bK
	ah = F & 65535
	ai = ah << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cN
	eY = *(*float64)(unsafe.Add(a, uint32(ag+ai+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = eY
C:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aX
	Fn10157(m, b+1280, b+992, 262944, 3174360)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cR
	aj = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cS == 7 {
		goto D
	}
	k = aj
E:
	if k == 0 {
		l = aj
		goto F
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bN
F:
	if l == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(G)>>16) != l {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ak = c + bO
	al = G & 65535
	am = al << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cT
	e0 = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = e0
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cX
	Fn9881(m, l0, b+960, b+944)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = 2
	h = float64(0)
d:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a2
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	Fn9906(m, b+1216, b+928, b+912)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(a3+-1) {
		goto H
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto e
	}
f:
	an = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c6 == 7 {
		goto I
	}
	n = an
J:
	if n == 0 {
		o = an
		goto K
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bV
K:
	if o == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3174504+o<<2&28)))
	if int32(uint32(H)>>16) != o {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ao = c + bW
	ap = H & 65535
	aq = ap << 3
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c7
	e2 = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = e2
L:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a7
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = db
	Fn9881(m, b+1152, b+816, b+800)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(a9+-1) {
		goto M
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto b
	}
m:
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = df
	ar = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dg == 7 {
		goto N
	}
	p = ar
O:
	if p == 0 {
		q = ar
		goto P
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b0
P:
	if q == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3174576+q<<2&28)))
	if int32(uint32(I)>>16) != q {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	as = c + b1
	at = I & 65535
	au = at << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dh
	e4 = *(*float64)(unsafe.Add(a, uint32(as+au+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = e4
Q:
	R = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dn
	Fn9870(m, b+1264, b+752, b+736, b+720)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dp
	av = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq == 7 {
		goto R
	}
	r = av
S:
	if r == 0 {
		s = av
		goto T
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = b4
T:
	if s == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3174648+s<<2&28)))
	if int32(uint32(J)>>16) != s {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aw = c + b5
	ax = J & 65535
	ay = ax << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dr
	e6 = *(*float64)(unsafe.Add(a, uint32(aw+ay+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = e6
U:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = T
	ba = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = du
	Fn9870(m, b+1232, b+688, b+672, b+656)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	if 1 < uint64(e+-1) {
		goto V
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto g
	}
	f = e
	g = h
p:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dA
	az = 0
	e8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dB == 7 {
		goto W
	}
	t = az
X:
	if t == 0 {
		u = az
		goto Y
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b9
Y:
	if u == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3174720+u<<2&28)))
	if int32(uint32(K)>>16) != u {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aA = c + ca
	aB = K & 65535
	aC = aB << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dC
	e9 = *(*float64)(unsafe.Add(a, uint32(aA+aC+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = e9
Z:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = V
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bd
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	Fn9870(m, b+3376, b+608, b+592, b+576)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(bf+-1) {
		goto aa
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto h
	}
c:
	co = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if co == 0 {
		goto ab
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d8
	Fn9166(m, b+3376, b+368, 163968, b+352, 3174936, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ea
	aH = 0
	fc = *(*float64)(unsafe.Add(a, uint32(l1)))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eb == 7 {
		goto ac
	}
	x = aH
ad:
	if x == 0 {
		y = aH
		goto ae
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cq
ae:
	if y == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3175008+y<<2&28)))
	if int32(uint32(N)>>16) != y {
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aI = c + cr
	aJ = N & 65535
	aK = aJ << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ec
	fd = *(*float64)(unsafe.Add(a, uint32(aI+aK+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = fd
af:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bl
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eg
	Fn9881(m, b+1248, b+320, b+304)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if cu == 0 {
		goto ag
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ek
	Fn9166(m, b+3376, b+288, 163984, b+272, 3175080, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = em
	aL = 0
	fe = *(*float64)(unsafe.Add(a, uint32(l1)))
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if en == 7 {
		goto ah
	}
	z = aL
ai:
	if z == 0 {
		A = aL
		goto aj
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cw
aj:
	if A == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+3175152+A<<2&28)))
	if int32(uint32(O)>>16) != A {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aM = c + cx
	aN = O & 65535
	aO = aN << 3
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eo
	ff = *(*float64)(unsafe.Add(a, uint32(aM+aO+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ff
ak:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Z
	bn = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bn
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	Fn9870(m, b+3376, b+240, b+224, b+208)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = f
	if 1 < uint64(f+-1) {
		goto al
	}
	bF = float64(0)
	if base.F64_gt(g, bF)|base.F64_lt(g, bF) == 1 {
		goto t
	}
u:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eM
	aT = 0
	fi = *(*float64)(unsafe.Add(a, uint32(l1)))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eN == 7 {
		goto am
	}
	D = aT
an:
	if D == 0 {
		E = aT
		goto ao
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cI
ao:
	if E == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+3175368+E<<2&28)))
	if int32(uint32(Q)>>16) != E {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aU = c + cJ
	aV = Q & 65535
	aW = aV << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eO
	fj = *(*float64)(unsafe.Add(a, uint32(aU+aW+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = fj
w:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ad
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = br
	bs = 4681804623709732864
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	eR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eS
	*(*int64)(unsafe.Add(a, uint32(b))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eU
	Fn9876(m, b+3376, b+48, b+32, b+16, b)
	a = m.M
	cL = m.ExcPending
	if cL == 0 {
		eV = *(*int64)(unsafe.Add(a, uint32(b)+3384))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(b)+3376))
		*(*int64)(unsafe.Add(a, uint32(l0))) = eW
		e = f
		h = g
		goto d
	}
a:
	return
z:
	i = base.I32_trunc_sat_f64_u(eX)
	goto A
j:
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cP
	Fn9162(m, b+3376, b+1008, 245536, 3174288)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto C
D:
	k = base.I32_trunc_sat_f64_u(eZ)
	goto E
k:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cV
	Fn9162(m, b+3376, b+976, 279016, 3174432)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto G
b:
	m.G0 = b + 3392
	return
e:
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a4
	a5 = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a5
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	Fn9906(m, b+1184, b+880, b+864)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(a6+-1) {
		goto ap
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto f
	}
	goto b
H:
	if a3 == 0 {
		goto e
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c1
	bS = Fn10003(m, b+896)
	a = m.M
	if bS != 0 {
		goto f
	}
	goto e
ap:
	if a6 == 0 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c5
	bU = Fn10003(m, b+848)
	a = m.M
	if bU == 0 {
		goto b
	}
	goto f
I:
	n = base.I32_trunc_sat_f64_u(e1)
	goto J
l:
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c9
	Fn9162(m, b+3376, b+832, 267952, 3174504)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto L
M:
	if a9 == 0 {
		goto m
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dd
	bZ = Fn10003(m, b+784)
	a = m.M
	if bZ != 0 {
		goto b
	}
	goto m
N:
	p = base.I32_trunc_sat_f64_u(e3)
	goto O
n:
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dj
	Fn9162(m, b+3376, b+768, 269176, 3174576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto Q
R:
	r = base.I32_trunc_sat_f64_u(e5)
	goto S
o:
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dt
	Fn9162(m, b+3376, b+704, 264544, 3174648)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto U
g:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dy
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bc
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	f = bc
	g = e7
	goto p
V:
	if e == 0 {
		goto g
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dx
	b8 = Fn10003(m, b+640)
	a = m.M
	if b8 != 0 {
		f = e
		g = h
		goto p
	}
	goto g
W:
	t = base.I32_trunc_sat_f64_u(e8)
	goto X
q:
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dE
	Fn9162(m, b+3376, b+624, 268080, 3174720)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto Z
h:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bg
	bh = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bh
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bg
	Fn9906(m, b+1104, b+544, b+528)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(bi+-1) {
		goto aq
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto c
	}
ar:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if cg == 0 {
		goto as
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dQ
	Fn9166(m, b+1296, b+496, 156064, b+480, 3174792, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dS
	Fn9907(m, b+3376, b+464)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dU
	aD = 0
	fa = *(*float64)(unsafe.Add(a, uint32(l1)))
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dV == 7 {
		goto at
	}
	v = aD
au:
	if v == 0 {
		w = aD
		goto av
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cj
av:
	if w == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3174864+w<<2&28)))
	if int32(uint32(L)>>16) != w {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aE = c + ck
	aF = L & 65535
	aG = aF << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = dW
	fb = *(*float64)(unsafe.Add(a, uint32(aE+aG+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = fb
aw:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bj
	bk = 4681456628279541760
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	Fn9876(m, b+3376, b+432, b+416, b+400, b+384)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d4
	e = f
	h = g
	goto d
aa:
	if bf == 0 {
		goto h
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dI
	cd = Fn10003(m, b+560)
	a = m.M
	if cd != 0 {
		goto c
	}
	goto h
aq:
	if bi == 0 {
		goto c
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	cf = Fn10003(m, b+512)
	a = m.M
	if cf == 0 {
		goto c
	}
	goto ar
as:
	Fn10017(m, 42, 96824)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	v = base.I32_trunc_sat_f64_u(fa)
	goto au
x:
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dY
	Fn9162(m, b+3376, b+448, 245008, 3174864)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto aw
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	x = base.I32_trunc_sat_f64_u(fc)
	goto ad
r:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ee
	Fn9162(m, b+3376, b+336, 277048, 3175008)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto af
ah:
	z = base.I32_trunc_sat_f64_u(fe)
	goto ai
s:
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eq
	Fn9162(m, b+3376, b+256, 268080, 3175152)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto ak
t:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ey
	Fn9166(m, b+3376, b+176, 128088, b+160, 3175224, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eA
	aP = 0
	fg = *(*float64)(unsafe.Add(a, uint32(l1)))
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eB == 7 {
		goto ax
	}
	B = aP
ay:
	if B == 0 {
		C = aP
		goto az
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cC
az:
	if C == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+3175296+C<<2&28)))
	if int32(uint32(P)>>16) != C {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aQ = c + cD
	aR = P & 65535
	aS = aR << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = eC
	fh = *(*float64)(unsafe.Add(a, uint32(aQ+aS+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = fh
aA:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ab
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bp
	bq = 4681815618826010624
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eI
	Fn9876(m, b+3376, b+128, b+112, b+96, b+80)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eK
	e = f
	h = g
	goto d
al:
	if f == 0 {
		goto u
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
	cA = Fn10003(m, b+192)
	a = m.M
	if cA == 0 {
		goto u
	}
	goto t
ax:
	B = base.I32_trunc_sat_f64_u(fg)
	goto ay
y:
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	Fn9162(m, b+3376, b+144, 245008, 3175296)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aA
am:
	D = base.I32_trunc_sat_f64_u(fi)
	goto an
v:
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eQ
	Fn9162(m, b+3376, b+64, 245008, 3175368)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn4665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bh, b, bi, bj, B, D, c, g, bk, bl, E, bm, bn, F, t, bo int32
	var G, bp, bq, H, u, br, I, bs, bt, J, k, K, bu, bv, L, l int32
	var N, bw, bx, O, h, by, bz, P, bA, bB, Q, v, bC, R, bD, bE int32
	var S, w, bF, T, bG, bH, U, n, V, bI, bJ, W, o, X, bK, bL int32
	var Y, i, bM, bN, Z, bO, bP, aa, x, bQ, ab, bR, bS, ac, y, bT int32
	var ad, bU, bV, ae, p, af, bW, bX, ag, q, ah, bY, bZ, ai, j, b0 int32
	var b1, aj, b2, b3, ak, z, b4, al, b5, b6, am, A, b7, an, b8, b9 int32
	var ao, r, ap, ca, cb, aq, s, ar, cc, cd, as, f, at, ce, cf, C int32
	var au, e, av, cg, ch, ci, aw, cj, ck, cl, cm int32
	var d, ax, cn, co, cp, cq, ay, cr, cs, ct, cu, az, cv, cw, cx, cy int64
	var aA, cz, cA, cB, cC, aB, cD, cE, cF, cG, aC, cH, cI, cJ, cK, aD int64
	var cL, cM, cN, cO, aE, cP, cQ, cR, cS, aF, cT, cU, cV, cW, aG, cX int64
	var cY, cZ, c0, aH, c1, c2, c3, c4, aI, c5, c6, c7, c8, aJ, c9, da int64
	var db, dc, aK, dd, de, df, dg, aL, dh, di, dj, dk, aM, dl, dm, dn int64
	var do, aN, dp, dq, dr, ds, aO, dt, du, dv, dw, aP, dx, dy, dz, dA int64
	var aQ, dB, dC, dD, dE, aR, dF, dG, dH, aS, dI, dJ, aT, aU, dK, dL int64
	var dM, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb float64
	var bc, bd, be, bf, bg, dN, dO float64
	bh = m.G0
	b = bh - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1408)) < 131073 {
		goto b
	}
	Fn8678(m, b+1408)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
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
	B = Fn10114(m, l1, 2)
	a = m.M
	D = 3
	Fn9120(m, b+1392, D)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	g = c + base.I32_trunc_sat_f64_u(aW)
	bk = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bk)
	bl = 17347
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695098337764835328
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4695099368556986368
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4695099505995939840
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if E != 0 {
		goto c
	}
	bm = Fn10115(m, 797736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(bm)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cp
	Fn9394(m, b+1040, b+688, 2518944, b+672)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	F = 2
	Fn9120(m, b+1376, F)
	a = m.M
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	t = c + base.I32_trunc_sat_f64_u(aX)
	bo = 17219
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 4695100536788090880
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4695100055751753728
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if G != 0 {
		goto e
	}
	bp = Fn10115(m, 797904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bp)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ct
	Fn9394(m, b+1040, b+656, 2519016, b+640)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
f:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	H = 2
	Fn9120(m, b+1360, H)
	a = m.M
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	u = c + base.I32_trunc_sat_f64_u(aY)
	br = 17219
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 4695101979897102336
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4695101430141288448
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if I != 0 {
		goto g
	}
	bs = Fn10115(m, 798048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bs)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cx
	Fn9394(m, b+1040, b+624, 2519088, b+608)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
h:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	J = 2
	Fn9120(m, b+1344, J)
	a = m.M
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	k = c + base.I32_trunc_sat_f64_u(aZ)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(cy)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = aY
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aX
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if K != 0 {
		goto i
	}
	bu = Fn10115(m, 798112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(bu)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cB
	Fn9394(m, b+1040, b+592, 2519160, b+576)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
j:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	L = 2
	Fn9120(m, b+1328, L)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	l = c + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(cC)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = aZ
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = aW
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	if N != 0 {
		goto k
	}
	bw = Fn10115(m, 798144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bw)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	Fn9394(m, b+1040, b+560, 2519232, b+544)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
l:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	O = 3
	Fn9120(m, b+1312, O)
	a = m.M
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	h = c + base.I32_trunc_sat_f64_u(a1)
	by = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(by)
	bz = 17347
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bz)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695103491725590528
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4695103629164544000
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4695103766603497472
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	if P != 0 {
		goto m
	}
	bA = Fn10115(m, 798224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bA)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	Fn9394(m, b+1040, b+528, 2519304, b+512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
n:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	Q = 2
	Fn9120(m, b+1296, Q)
	a = m.M
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	v = c + base.I32_trunc_sat_f64_u(a2)
	bC = 17219
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 4695104728676171776
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4695104247639834624
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	if R != 0 {
		goto o
	}
	bD = Fn10115(m, 798376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bD)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cN
	Fn9394(m, b+1040, b+496, 2519376, b+480)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
p:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	S = 2
	Fn9120(m, b+1280, S)
	a = m.M
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	w = c + base.I32_trunc_sat_f64_u(a3)
	bF = 17219
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(bF)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = 4695105965626753024
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4695105484590415872
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if T != 0 {
		goto q
	}
	bG = Fn10115(m, 798520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bG)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
	Fn9394(m, b+1040, b+464, 2519448, b+448)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
r:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	U = 2
	Fn9120(m, b+1264, U)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	n = c + base.I32_trunc_sat_f64_u(a4)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = a3
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = a2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if V != 0 {
		goto s
	}
	bI = Fn10115(m, 798552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bI)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	Fn9394(m, b+1040, b+432, 2519520, b+416)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
t:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	W = 2
	Fn9120(m, b+1248, W)
	a = m.M
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	o = c + base.I32_trunc_sat_f64_u(a5)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(cW)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = a4
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = a1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if X != 0 {
		goto u
	}
	bK = Fn10115(m, 798584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bK)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cZ
	Fn9394(m, b+1040, b+400, 2519592, b+384)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
v:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	Y = 3
	Fn9120(m, b+1232, Y)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	i = c + base.I32_trunc_sat_f64_u(a6)
	bM = 67
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bM)
	bN = 17347
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(bN)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695107271296811008
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4695107477455241216
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 4695107614894194688
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if Z != 0 {
		goto w
	}
	bO = Fn10115(m, 798680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(bO)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c3
	Fn9394(m, b+1040, b+368, 2519664, b+352)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
x:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	aa = 2
	Fn9120(m, b+1216, aa)
	a = m.M
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	x = c + base.I32_trunc_sat_f64_u(a7)
	bQ = 17219
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = 4695108714405822464
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4695108164650008576
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if ab != 0 {
		goto y
	}
	bR = Fn10115(m, 798840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bR)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aI
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	Fn9394(m, b+1040, b+336, 2519736, b+320)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
z:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	ac = 2
	Fn9120(m, b+1200, ac)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	y = c + base.I32_trunc_sat_f64_u(a8)
	bT = 17219
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = 4695109951356403712
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4695109470320066560
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if ad != 0 {
		goto A
	}
	bU = Fn10115(m, 798984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(bU)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = db
	Fn9394(m, b+1040, b+304, 2519808, b+288)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
B:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	ae = 2
	Fn9120(m, b+1184, ae)
	a = m.M
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	p = c + base.I32_trunc_sat_f64_u(a9)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(dc)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = a8
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = a7
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if af != 0 {
		goto C
	}
	bW = Fn10115(m, 799016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bW)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aK
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	Fn9394(m, b+1040, b+272, 2519880, b+256)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
D:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	ag = 2
	Fn9120(m, b+1168, ag)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	q = c + base.I32_trunc_sat_f64_u(ba)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = a9
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = a6
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if ah != 0 {
		goto E
	}
	bY = Fn10115(m, 799048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(bY)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	Fn9394(m, b+1040, b+240, 2519952, b+224)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
F:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	ai = 3
	Fn9120(m, b+1152, ai)
	a = m.M
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	j = c + base.I32_trunc_sat_f64_u(bb)
	b0 = 67
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(b0)
	b1 = 17347
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695107271296811008
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695107477455241216
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 4695107614894194688
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if aj != 0 {
		goto G
	}
	b2 = Fn10115(m, 799080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(b2)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aM
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dn
	Fn9394(m, b+1040, b+208, 2520024, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
H:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	ak = 2
	Fn9120(m, b+1136, ak)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	z = c + base.I32_trunc_sat_f64_u(bc)
	b4 = 17219
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = 4695108714405822464
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4695108164650008576
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if al != 0 {
		goto I
	}
	b5 = Fn10115(m, 799120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(b5)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dr
	Fn9394(m, b+1040, b+176, 2520096, b+160)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
J:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	am = 2
	Fn9120(m, b+1120, am)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	A = c + base.I32_trunc_sat_f64_u(bd)
	b7 = 17219
	*(*uint16)(unsafe.Add(a, uint32(A)+16)) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = 4695109951356403712
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 4695109470320066560
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if an != 0 {
		goto K
	}
	b8 = Fn10115(m, 799152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(b8)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dv
	Fn9394(m, b+1040, b+144, 2520168, b+128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
L:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	ao = 2
	Fn9120(m, b+1104, ao)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	r = c + base.I32_trunc_sat_f64_u(be)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(dw)
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = bd
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = bc
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if ap != 0 {
		goto M
	}
	ca = Fn10115(m, 799184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ca)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	Fn9394(m, b+1040, b+112, 2520240, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
N:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	aq = 2
	Fn9120(m, b+1088, aq)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	s = c + base.I32_trunc_sat_f64_u(bf)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(do)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = be
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = bb
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if ar != 0 {
		goto O
	}
	cc = Fn10115(m, 799216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(cc)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dD
	Fn9394(m, b+1040, b+80, 2520312, b+64)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
P:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	as = 4
	Fn9120(m, b+1072, as)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	f = c + base.I32_trunc_sat_f64_u(bg)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(dk)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dE)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a5
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = a0
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ba
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = bf
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if at != 0 {
		goto Q
	}
	ce = Fn10115(m, 799248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ce)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	Fn9394(m, b+1040, b+48, 2520384, b+32)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
R:
	C = c + B
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(aS)
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = bg
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto S
	}
	Fn10056(m, B)
	a = m.M
S:
	au = 28
	Fn9120(m, b+1040, au)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dJ
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	e = c + base.I32_trunc_sat_f64_u(dN)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4695113318610763776
	aT = 4695113112452333568
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4694703544370987008
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4695113662208147456
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 4694781815854989312
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 4694781884574466048
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 4694782022013419520
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 4694477800889909248
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = 4694782159452372992
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -4340410370284633277
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 4694450656696598528
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = 4694451137732935680
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = 4694782228171849728
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = -1010580541
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = 4694782296891326464
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = 4694782365610803200
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = 4695113799647100928
	cg = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+93)) = uint16(cg)
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = 4695114005805531136
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = 4695114143244484608
	*(*uint8)(unsafe.Add(a, uint32(e)+95)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = 4695114280683438080
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = 4695114486841868288
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4695114624280821760
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = 4695114761719775232
	*(*int64)(unsafe.Add(a, uint32(e)+208)) = 4695115036597682176
	*(*int64)(unsafe.Add(a, uint32(e)+216)) = 4695115311475589120
	*(*int64)(unsafe.Add(a, uint32(e)+224)) = 4695115792511926272
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = 4846932869551178691
	*(*int64)(unsafe.Add(a, uint32(e)+240)) = 4695116273548263424
	*(*int64)(unsafe.Add(a, uint32(e)+248)) = 4695116548426170368
	ch = 49987
	*(*uint16)(unsafe.Add(a, uint32(e)+232)) = uint16(ch)
	*(*int64)(unsafe.Add(a, uint32(e)+256)) = 4694548032195133440
	ci = 17347
	*(*uint16)(unsafe.Add(a, uint32(e)+234)) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(e)+264)) = aT
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(au)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if aw != 0 {
		goto T
	}
	cj = Fn10115(m, 799720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(cj)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = dM
	Fn9394(m, b+1040, b+16, 2520456, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
U:
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*uint8)(unsafe.Add(a, uint32(C)+32)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = dO
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto V
	}
	Fn10056(m, B)
	a = m.M
V:
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	cm = Fn10113(m, cl+6595, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cm)
	m.G0 = b + 3456
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(E)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(G)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(I)
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(K)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(N)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(P)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(R)
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(T)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(V)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(X)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Z)
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(ab)
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(ad)
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(af)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(ah)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aj)
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(al)
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(an)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(ap)
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ar)
	goto P
Q:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(at)
	goto R
T:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aw)
	goto U
}
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, b, by, bz, V, c, h, bA, i, B, bB, W, X, Y, bC, bD int32
	var bE, bF, bG, bH, Z, j, bI, k, C, bJ, aa, ab, ac, bK, ad, l int32
	var bL, n, D, bM, ae, af, ag, bN, bO, bP, bQ, ah, bR, bS, bT, ai int32
	var o, bU, p, E, bV, aj, ak, al, bW, bX, am, q, bY, r, F, bZ int32
	var an, ao, ap, b0, b1, b2, b3, aq, g, f, b4, b5, b6, s, G, b7 int32
	var ar, as, at, b8, b9, ca, cb, au, cc, cd, ce, cf, cg, ch, ci, cj int32
	var t, H, ck, av, aw, ax, cl, cm, u, I, cn, ay, az, aA, co, cp int32
	var cq, aB, cr, cs, ct, cu, cv, aC, v, cw, w, J, cx, aD, aE, aF int32
	var cy, cz, aG, x, cA, y, K, cB, aH, aI, aJ, cC, cD, cE, aK, z int32
	var cF, A, L, cG, aL, aM, aN, cH, cI int32
	var d, cJ, cK, cL, cM, aO, aP, aQ, aR, cN, cO, aS, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aT, aU, aV, c4, aW int64
	var c5, c6, aX, c7, c8, c9, da, db, dc, N, dd, de, df, dg, aY, aZ int64
	var a0, a1, dh, di, dj, dk, a2, dl, a3, a4, dm, dn, a5, do, a6, dp int64
	var dq, a7, dr, ds, dt, du, dv, dw, dx, dy, dz, a8, dA, dB, dC, dD int64
	var dE, a9, ba, bb, bc, O, bd, dF, dG, be, bf, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, P, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, bg, bh, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, bi, bj, ep, eq, er, es int64
	var et, eu, ev, ew, bk, bl, bm, bn, ex, ey, ez, eA, eB, eC, eD, eE int64
	var Q, R, bo, bp, eF, eG, eH, eI int64
	var eJ, eK, bq, br, bs, eL, eM, eN, eO, eP, eQ, eR, S, eS, bt, bu float64
	var eT, eU, eV, eW, eX, eY, bv, bw, eZ, e0, e1, e2, T, e3, e4, e5 float64
	var U, e6, e7, e8, e9, fa, fb, fc, fd, e float64
	bx = m.G0
	b = bx - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(by-(b+1120)) < 131073 {
		goto g
	}
	Fn8678(m, b+1120)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	d = 0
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
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cJ == 7 {
		goto y
	}
	h = V
z:
	if h == 0 {
		i = V
		goto A
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bA
A:
	if i == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[39])))
	if int32(uint32(B)>>16) != i {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	W = c + bB
	X = B & 65535
	Y = X << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cK
	eK = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eK
B:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aO
	Fn10157(m, b+1088, b+800, 125312, 3030432)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if aQ != 1 {
		goto C
	}
	br = float64(0)
	if base.F64_eq(bq, br) != 0 {
		goto i
	}
	e = br
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 3184
	return
a:
	return
y:
	h = base.I32_trunc_sat_f64_u(eJ)
	goto z
h:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cM
	Fn9162(m, b+3168, b+816, 245536, 3030360)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto B
i:
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aR != 72 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eL))))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bE)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 4611686018427387904
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aS
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if cP != aS {
		goto F
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_lt(eM, float64(2)) == 0 {
		goto j
	}
k:
	e = float64(0)
	goto b
C:
	bs = float64(0)
	if base.I32_wrap_i64(aQ) != 1 {
		e = bs
		goto b
	}
	if base.I32_trunc_sat_f64_u(bq) != 0 {
		e = bs
		goto b
	}
	goto i
D:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cO
	Fn9872(m, b+1072, b+784)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto E
j:
	Z = 0
	eN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto G
	}
	j = Z
H:
	if j == 0 {
		k = Z
		goto I
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bI
I:
	if k == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[40])))
	if int32(uint32(C)>>16) != k {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aa = c + bJ
	ab = C & 65535
	ac = ab << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cV
	eO = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eO
J:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cZ
	ad = 0
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0 == 7 {
		goto K
	}
	l = ad
L:
	if l == 0 {
		n = ad
		goto M
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bL
M:
	if n == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[41])))
	if int32(uint32(D)>>16) != n {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ae = c + bM
	af = D & 65535
	ag = af << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c1
	eQ = *(*float64)(unsafe.Add(a, uint32(ae+ag+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eQ
N:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aT
	Fn10157(m, b+3168, b+704, 125312, 3030648)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aV
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c4
	if aV != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_add(eR, float64(1))
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bQ != 195 {
		goto c
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if c7 != 1 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ge(S, float64(0)) == 0 {
		goto c
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ah = c + base.I32_trunc_sat_f64_u(eS)
	bR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(S, base.F64_convert_i32_s(bR)) == 0 {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(S))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bS)
Q:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dc
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if N != 1 {
		goto R
	}
	if base.F64_ne(bt, float64(33)) != 0 {
		goto k
	}
S:
	ai = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto T
	}
	o = ai
U:
	if o == 0 {
		p = ai
		goto V
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bU
V:
	if p == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[42])))
	if int32(uint32(E)>>16) != p {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aj = c + bV
	ak = E & 65535
	al = ak << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = de
	eU = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eU
W:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aY
	Fn10157(m, b+3168, b+608, 125312, 3030792)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	am = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto X
	}
	q = am
Y:
	if q == 0 {
		r = am
		goto Z
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bY
Z:
	if r == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[43])))
	if int32(uint32(F)>>16) != r {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	an = c + bZ
	ao = F & 65535
	ap = ao << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = di
	eW = *(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eW
aa:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a2
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dl
	if base.I32_wrap_i64(a2) == 0 {
		goto ab
	}
	a3 = 4683347788279316480
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a4
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	Fn9303(m, b+3168, b+576, b+560, 1558171334)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	do = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = do
	if a5 != 1 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_add(eX, float64(1))
ad:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = du
	Fn9166(m, b+3168, b+512, 125312, b+496, 3030936, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dw
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = base.I32_trunc_sat_f64_u(eY)
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dx == 7 {
		goto ae
	}
	g = 0
af:
	f = c + g
ag:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	Fn5584(m, b+3168, b+480)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(a8+-1) {
		goto ah
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto e
	}
f:
	aC = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ei == 7 {
		goto ai
	}
	v = aC
aj:
	if v == 0 {
		w = aC
		goto ak
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cw
ak:
	if w == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[44])))
	if int32(uint32(J)>>16) != w {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aD = c + cx
	aE = J & 65535
	aF = aE << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ej
	e8 = *(*float64)(unsafe.Add(a, uint32(aD+aF+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = e8
al:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if eo != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_add(e9, float64(2))
an:
	aG = 0
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto ao
	}
	x = aG
ap:
	if x == 0 {
		y = aG
		goto aq
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cA
aq:
	if y == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[45])))
	if int32(uint32(K)>>16) != y {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aH = c + cB
	aI = K & 65535
	aJ = aI << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eu
	fb = *(*float64)(unsafe.Add(a, uint32(aH+aJ+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = fb
ar:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	Fn10157(m, b+3168, b+208, 125312, 3031584)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bn
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	Fn9874(m, b+944, b+192, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aK = 0
	fc = *(*float64)(unsafe.Add(a, uint32(l2)))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eB == 7 {
		goto as
	}
	z = aK
at:
	if z == 0 {
		A = aK
		goto au
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cF
au:
	if A == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[46])))
	if int32(uint32(L)>>16) != A {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aL = c + cG
	aM = L & 65535
	aN = aM << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eC
	fd = *(*float64)(unsafe.Add(a, uint32(aL+aN+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = fd
s:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Q
	bo = 4628574517030027264
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bo
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	eH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	Fn9876(m, b+3168, b+128, b+112, b+96, b+80)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = float64(1)
	goto b
F:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	bG = Fn10149(m, b+768, b+752)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == -1 {
		goto k
	}
	goto j
G:
	j = base.I32_trunc_sat_f64_u(eN)
	goto H
l:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cX
	Fn9162(m, b+3168, b+736, 45304, 3030504)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto J
K:
	l = base.I32_trunc_sat_f64_u(eP)
	goto L
m:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c3
	Fn9162(m, b+3168, b+720, 245536, 3030576)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto N
O:
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c6
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aW
	Fn9558(m, b+1040, b+688, b+672)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto P
c:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = db
	Fn9869(m, b+1024, b+656, b+640)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto Q
R:
	bu = float64(0)
	if base.I32_wrap_i64(N) != 1 {
		e = bu
		goto b
	}
	if base.I32_trunc_sat_f64_u(bt) != 33 {
		e = bu
		goto b
	}
	goto S
T:
	o = base.I32_trunc_sat_f64_u(eT)
	goto U
n:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dg
	Fn9162(m, b+3168, b+624, 245536, 3030720)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto W
X:
	q = base.I32_trunc_sat_f64_u(eV)
	goto Y
o:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dk
	Fn9162(m, b+3168, b+592, 245536, 3030864)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto aa
av:
	Fn10017(m, 42, 96824)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dq
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	Fn9558(m, b+896, b+544, b+528)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ad
ae:
	g = aq
	goto af
e:
	if g != 0 {
		goto aw
	}
	s = 0
ax:
	if s == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3031008+s<<2&28)))
	if int32(uint32(G)>>16) != s {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = c + b7
	as = G & 65535
	at = as << 3
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dC
	eZ = *(*float64)(unsafe.Add(a, uint32(ar+at+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eZ
ay:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	Fn10157(m, b+3168, b+432, 125312, 3031080)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	Fn9067(m, b+3168, b+416)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = O
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bd
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = O
	if base.I32_wrap_i64(O) != 4 {
		goto az
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = be
	bf = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	Fn9085(m, b+992, b+400)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	au = base.B2i32(dH == 1)
aA:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if dI != 1 {
		goto u
	}
	if au == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_add(e0, e1)
aB:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if cd == 0 {
		goto av
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dQ
	Fn9166(m, b+960, b+352, 125312, b+336, 3031152, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aR != 72 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+aq)))
	P = 1
	T = base.F64_convert_i32_u(cf)
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = T
	dU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if dU != 1 {
		goto v
	}
	if P != 1 {
		goto v
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if base.F64_lt(e3, T) == 0 {
		goto f
	}
aE:
	if g != 0 {
		goto aF
	}
	t = 0
aG:
	if t == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3031224+t<<2&28)))
	if int32(uint32(H)>>16) != t {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = c + ck
	aw = H & 65535
	ax = aw << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dZ
	e4 = *(*float64)(unsafe.Add(a, uint32(av+ax+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = e4
aH:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d3
	if g != 0 {
		goto aI
	}
	u = 0
aJ:
	if u == 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3031296+u<<2&28)))
	if int32(uint32(I)>>16) != u {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = c + cn
	az = I & 65535
	aA = az << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d4
	e5 = *(*float64)(unsafe.Add(a, uint32(ay+aA+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = e5
aK:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn10157(m, b+3168, b+32, 125312, 3031368)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d8
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if cq != 195 {
		goto d
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if d9 != 1 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_ge(U, float64(0)) == 0 {
		goto d
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aB = c + base.I32_trunc_sat_f64_u(e6)
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(U, base.F64_convert_i32_s(cr)) == 0 {
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(U))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(cs)
aL:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eh
	goto ag
ah:
	if a8 == 0 {
		goto e
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	b5 = Fn10003(m, b+464)
	a = m.M
	if b5 != 0 {
		goto f
	}
	goto e
aw:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	s = b6
	goto ax
t:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dE
	Fn9162(m, b+3168, b+448, 245536, 3031008)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto ay
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4607182418800017408
	au = 1
	goto aA
u:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn9558(m, b+976, b+384, b+368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto aB
aC:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dS
	Fn9872(m, b+3168, b+320)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	P = dT
	T = e2
	goto aD
v:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	ch = Fn10149(m, b+304, b+288)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != -1 {
		goto f
	}
	goto aE
aF:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	t = cj
	goto aG
w:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	Fn9162(m, b+3168, b+64, 45304, 3031224)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto aH
aI:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	u = cm
	goto aJ
x:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	Fn9162(m, b+3168, b+48, 245536, 3031296)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto aK
d:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed
	Fn9869(m, b+3168, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ef
	goto aL
ai:
	v = base.I32_trunc_sat_f64_u(e7)
	goto aj
p:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = el
	Fn9162(m, b+3168, b+272, 45304, 3031440)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto al
am:
	bi = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	Fn9558(m, b+3168, b+256, b+240)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = es
	goto an
ao:
	x = base.I32_trunc_sat_f64_u(fa)
	goto ap
q:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	Fn9162(m, b+3168, b+224, 245536, 3031512)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto ar
as:
	z = base.I32_trunc_sat_f64_u(fc)
	goto at
r:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	Fn9162(m, b+3168, b+144, 264992, 3031656)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a6, a, a7, a8, a9, ba, bb, bc, bd, be, d, I, u, e, J, bf int32
	var bg, K, bh, v, bi, bj, bk, L, bl, bm, l, bn, bo, w, x, N int32
	var y, O, P, bp, bq, br, bs, bt, Q, R, bu, bv, bw, bx, by, S int32
	var bz, T, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, U, f int32
	var bM, bN, V, bO, bP, W, g, bQ, bR, X, bS, bT, bU, bV, bW, bX int32
	var n, k, bY, Y, bZ, b0, Z, z, b1, b2, b3, aa, b4, b5, b6, ab int32
	var b7, b8, b9 int32
	var c, ac, ad, ae, ca, cb, cc, cd, ce, cf, af, ag, cg, ah, ch, ci int64
	var cj, ck, h, cl, cm, cn, co, i, ai, aj, cp, cq, cr, cs, ct, ak int64
	var cu, cv, cw, cx, cy, al, cz, cA, am, cB, cC, an, ao, cD, cE, ap int64
	var aq, cF, cG, cH, cI, ar, cJ, cK, cL, as, at, au, av, cM, cN, cO int64
	var cP, cQ, cR, o, cS, cT, cU, cV, cW, cX, p, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, q, c7, c8, c9, da, db, dc, dd, aw, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, r int64
	var dw, dx, dy, dz, dA, ax, ay, dB, dC, s, dD, A, dE, dF, az, dG int64
	var dH, dI, dJ, dK, dL, dM, aA, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, aB, aC, aD, aE, aF, d0, aG, d1, aH, aI, B, C int64
	var aJ, d2, d3, aK, aL, D, aM, d4, d5, d6, d7, d8, d9, t, aN, j int64
	var aO, aP, ea, aQ, eb, ec, ed, E, aR, ee, ef, aS, aT, aU, eg, eh int64
	var ei, ej, F, ek, el, aV, em, en, eo, ep, aW, aX, eq, er, es, et int64
	var eu, ev int64
	var ew, ex, aY, aZ, ey, ez, a0, a1, a2, a3, eA, eB, a4, a5, eC, G float64
	var eD, H, eE, eF, eG, eH float64
	a6 = m.G0
	a = a6 - 3872
	m.G0 = a
	if 33030144 <= uint32(a+1824) {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a7-(a+1824)) < 131073 {
		goto l
	}
	Fn8678(m, a+1824)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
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
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ac
	ad = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ad
	ae = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	Fn9121(m, a+1808, a+1232, a+1216, a+1200)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cb
	Fn5553(m, a+1792, l1, a+1184)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cd
	Fn10157(m, a+1776, a+1168, 127048, 4988112)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cf
	Fn10157(m, a+1760, a+1152, 622128, 4988184)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ag
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cg
	ah = ag & 4294967295
	if ah == 72 {
		goto v
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ci
	Fn9115(m, a+1728, a+1136)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ck
	Fn10116(m, a+1120)
	b = m.M
v:
	be = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	I = base.I32_trunc_sat_f64_u(ew)
	u = d + I
	e = be
w:
	if ah != 72 {
		goto x
	}
	J = *(*int32)(unsafe.Add(b, uint32(u)))
	if J <= e {
		goto b
	}
	if uint32(J) <= uint32(e) {
		goto c
	}
	bf = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if uint32(bf) <= uint32(e) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(u)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bg+e<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = h
d:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aF
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = d0
	if base.I32_wrap_i64(aF) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(I)
	aG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aG
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d1
	Fn9424(m, a+1680, a+240, e)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
z:
	n = e + 1
e:
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aH
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aI
	B = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = B
	k = base.I32_wrap_i64(B)
	if 11 < uint32(k+-80) {
		goto A
	}
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = C
	E = C
B:
	if k&-129 != 67 {
		goto C
	}
	aR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aR
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ef
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aR
	Fn9060(m, a+1648, a+112, a+96)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	F = E
m:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = el
	aV = F
	ab = 0
D:
	if aV != 0 {
		goto E
	}
	if ab == 0 {
		goto F
	}
E:
	Fn10117(m)
	b = m.M
	em = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = en
	Fn9116(m, a+1504, a+80)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
F:
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ep
	Fn10157(m, a+1504, a+64, 316048, 4997904)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aW
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a))) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ev
	Fn5675(m, a+1504, l1, a+48, a+32, a+16, a)
	b = m.M
	b9 = m.ExcPending
	if b9 == 0 {
		e = n
		goto w
	}
a:
	return
c:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aE
	goto d
b:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if cr != 0 {
		goto G
	}
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	if base.I32_trunc_sat_f64_u(ey) == 0 {
		goto H
	}
G:
	Fn10117(m)
	b = m.M
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ct
	Fn9116(m, a+1504, a+1072)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(l1)
	l = d + l1
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(l)+1120)))
	ez = *(*float64)(unsafe.Add(b, uint32(l)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = ez
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ak
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cu
	Fn10157(m, a+1744, a+1056, 487464, 4997976)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cy
	Fn8760(m, a+1408, a+1040)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	al = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if al != 1 {
		goto I
	}
	w = base.F64_eq(a0, float64(0))
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(w)
	x = 0
	N = 2
	y = Fn10106(m, x, N)
	b = m.M
	O = Fn10106(m, x, N)
	b = m.M
	P = d + O
	*(*int32)(unsafe.Add(b, uint32(P))) = x
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cA
	Fn8778(m, a+1392, a+1024)
	b = m.M
	am = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(am+-1) {
		goto J
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
p:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cI
	Fn9539(m, a+1696, a+928)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
K:
	a3 = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = a3
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ar
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cL
	Fn9212(m, a+1504, a+912, a+896)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = a3
	Q = 0
	R = *(*int32)(unsafe.Add(b, _consts[2]))
	bu = Fn10113(m, R+8264, Q)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(bu)
	bv = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if bv == Q {
		goto L
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = as
	Fn10157(m, a+1616, a+880, 97256, 4998192)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = au
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cP
	Fn9870(m, a+1504, a+864, a+848, a+832)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cR
M:
	p = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = p
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cY
	if p == 0 {
		goto q
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	S = base.I32_trunc_sat_f64_u(eA)
	if p != 7 {
		goto N
	}
	if S == 0 {
		goto q
	}
N:
	bz = Fn10113(m, R+8265, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(bz)
	T = base.I32_wrap_i64(p)
	if T == 81 {
		goto O
	}
	if T != 72 {
		goto P
	}
	bA = *(*int32)(unsafe.Add(b, uint32(d+S)+12))
	if bA == 0 {
		goto Q
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c0
	Fn10157(m, a+1584, a+624, 129848, 4998264)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c6
	Fn9870(m, a+1504, a+608, a+592, a+576)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
R:
	eB = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	db = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = db
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = eB
r:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ax
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ay
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ay
	Fn9878(m, a+1504, a+448, a+432)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if s == 0 {
		goto S
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	if s != 7 {
		A = s
		H = G
		goto s
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		A = s
		H = G
		goto s
	}
S:
	dD = int64(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[47]))))
	eD = *(*float64)(unsafe.Add(b, uint32(l)+uint32(_consts[48])))
	A = dD
	H = eD
s:
	U = 3
	Fn9120(m, a+1504, U)
	b = m.M
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dF
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	f = d + base.I32_trunc_sat_f64_u(eE)
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(A)
	bM = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(bM)
	bN = 7
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(bN)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = H
	*(*int64)(unsafe.Add(b, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(U)
	V = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[49])))
	if V != 0 {
		goto T
	}
	bO = Fn10115(m, 665352)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(bO)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = az
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dI
	Fn9394(m, a+1504, a+416, 2421816, a+400)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
U:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dK
	Fn10112(m, y, 0, a+384)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+y))) = 1
	W = 3
	Fn9120(m, a+1504, W)
	b = m.M
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dM
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	g = d + base.I32_trunc_sat_f64_u(eF)
	bQ = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(bQ)
	bR = 18439
	*(*uint16)(unsafe.Add(b, uint32(g)+17)) = uint16(bR)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4693961855058575360
	*(*int64)(unsafe.Add(b, uint32(g)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = base.F64_convert_i32_u(y)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(W)
	X = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
	if X != 0 {
		goto V
	}
	bS = Fn10115(m, 665392)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(bS)
	aA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aA
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dP
	Fn9394(m, a+1504, a+368, 2421888, a+352)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
W:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dX
	Fn9876(m, a+1504, a+336, a+320, a+304, a+288)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dZ
	Fn10157(m, a+1504, a+272, 127048, 4998408)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aB
	Fn5746(m, a+1504, l1, a+256)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(b, uint32(l0))) = aD
	m.G0 = a + 3872
	return
x:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cm
	Fn9207(m, a+1504, a+1104)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = co
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	v = d + base.I32_trunc_sat_f64_u(ex)
	bi = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(bi) < 3 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if uint32(bj) <= 2 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(b, uint32(v)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bk)+16))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = i
g:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if 1 < uint64(aj+-1) {
		goto Y
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		n = e
		goto e
	}
	goto b
y:
	if h&4398046511104 != 0 {
		K = a + 1504
		*(*int64)(unsafe.Add(b, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
f:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ai
	goto g
X:
	if i&4398046511104 != 0 {
		L = a + 1472
		*(*int64)(unsafe.Add(b, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
Y:
	if aj == 0 {
		n = e
		goto e
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cq
	bl = Fn10003(m, a+1088)
	b = m.M
	if bl == 0 {
		n = e
		goto e
	}
	goto b
I:
	if base.I32_wrap_i64(al) != 1 {
		w = 0
		goto n
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(a0) == 0)
	goto n
o:
	an = 4691882197534113792
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ao
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ao
	Fn9303(m, a+1504, a+992, a+976, 614003005)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ap
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cG
	Fn9881(m, a+1696, a+960, a+944)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto K
J:
	if am == 0 {
		goto p
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cC
	bp = Fn10003(m, a+1008)
	b = m.M
	if bp == 0 {
		goto p
	}
	goto o
L:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = o
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = o
	Fn8733(m, a+1504, a+816, a+800, a+784)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cX
	goto M
t:
	eC = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dA
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = eC
	goto r
h:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = r
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = r
	Fn9052(m, a+1504, a+672, a+656, a+640)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto t
q:
	Fn10017(m, 42, 97192)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dp
	Fn10157(m, a+1568, a+512, 129848, 6277272)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dv
	Fn9870(m, a+1600, a+496, a+480, a+464)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto r
O:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dd
	Fn8778(m, a+1312, a+768)
	b = m.M
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(aw+-1) {
		goto Z
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto u
	}
	goto h
Q:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = q
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = q
	Fn8724(m, a+1504, a+560, a+544, a+528)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto R
u:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dh
	Fn10157(m, a+1584, a+736, 129848, 4998336)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dn
	Fn9870(m, a+1504, a+720, a+704, a+688)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto t
Z:
	if aw == 0 {
		goto h
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = df
	bE = Fn10003(m, a+752)
	b = m.M
	if bE == 0 {
		goto h
	}
	goto u
T:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(V)
	goto U
V:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(X)
	goto W
A:
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	aJ = 0
	if k == 72 {
		t = aJ
		goto i
	}
	if k == 195 {
		t = aJ
		goto i
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d3
	Fn9115(m, a+1504, a+224)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aK
	Fn10116(m, a+208)
	b = m.M
	eH = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	Y = base.I32_trunc_sat_f64_u(eH)
	D = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	aM = D & 4294967295
	if aM != 0 {
		goto aa
	}
	if Y == 0 {
		t = D
		goto i
	}
aa:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d5
	Fn8912(m, a+1504, a+176)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d9
	Fn9207(m, a+1664, a+160)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aV = D
	ab = base.B2i32(aM == 0) | base.B2i32(Y != 0)
	goto D
i:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aN
	if k != 72 {
		E = t
		goto B
	}
	Z = base.I32_trunc_sat_f64_u(eG)
	z = d + Z
	b1 = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(b1) < 2 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(b2) <= 1 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(z)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+b3)+8))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = j
k:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aP
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ea
	if base.I32_wrap_i64(aP) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(Z)
	aQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aQ
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eb
	Fn9424(m, a+1632, a+192, 1)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
ac:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ed
	F = t
	goto m
j:
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aO
	goto k
ab:
	if j&4398046511104 != 0 {
		aa = a + 1504
		*(*int64)(unsafe.Add(b, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
C:
	aT = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aT
	aU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aU
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aU
	Fn9878(m, a+1504, a+144, a+128)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ej
	F = E
	goto m
}
func Fn6893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bz, b, bA, bB, bC, c, g, ad, bD, bE, ae, h, bF, i, H, bG int32
	var af, ag, ah, bH, bI, bJ, ai, j, bK, k, I, bL, aj, ak, al, bM int32
	var bN, l, e, bO, bP, am, n, bQ, o, J, bR, an, ao, ap, bS, bT int32
	var aq, p, bU, q, K, bV, ar, as, at, bW, bX, bY, au, r, bZ, s int32
	var L, b0, av, aw, ax, b1, b2, b3, ay, t, b4, u, N, b5, az, aA int32
	var aB, b6, b7, b8, aC, v, b9, w, O, ca, aD, aE, aF, cb, cc, cd int32
	var ce, aG, x, cf, y, P, cg, aH, aI, aJ, ch, ci, aK, cj, ck, cl int32
	var cm, z, cn, A, Q, co, aL, aM, aN, cp, cq, cr, aO, B, cs, C int32
	var R, ct, aP, aQ, aR, cu, cv, cw, cx, cy, aS, D, cz, E, S, cA int32
	var aT, aU, aV, cB, cC, cD, cE, aW, F, cF, G, T, cG, aX, aY, aZ int32
	var cH, cI, cJ int32
	var d, a0, a1, a2, cK, cL, a3, cM, cN, cO, cP, cQ, cR, cS, cT, a4 int64
	var a5, a6, cU, cV, cW, cX, cY, cZ, a7, a8, c0, c1, a9, c2, c3, c4 int64
	var c5, c6, c7, ba, bb, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var dj, bc, bd, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, U, V, dy, dz, dA, dB, W, dC, dD, dE, dF, dG, dH, dI, be int64
	var bf, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, X, Y, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bg int64
	var bh, bi, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, Z, aa, bj, bk, eq, er, es, et, bl, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, bm, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, bn, bo, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, ab, ac, bp, bq, e7, e8, e9, fa int64
	var fb, br, bs, fc, fd, bt, bu, fe, ff, f, fg, fh, fi, fj, fk, fl float64
	var bv, bw, fm, fn, fo, fp, fq, fr, fs, ft, bx, by, fu, fv, fw, fx float64
	var fy, fz float64
	_, _ = bO, bP
	bz = m.G0
	b = bz - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bA-(b+1168)) < 131073 {
		goto f
	}
	Fn8678(m, b+1168)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
f:
	d = 0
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
	bC = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, bC, 1)
	a = m.M
	ad = c + g
	fb = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(ad)+8)) = fb
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(a0)
	if uint32(base.I32_wrap_i64(a0)) < 3 {
		goto y
	}
	Fn10056(m, g)
	a = m.M
y:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a1
	a2 = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a2
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a1
	Fn9906(m, b+992, b+912, b+896)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(a3+-1) {
		goto z
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto d
	}
A:
	ae = 0
	fc = *(*float64)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cQ == 7 {
		goto B
	}
	h = ae
C:
	if h == 0 {
		i = ae
		goto D
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bF
D:
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(H)>>16) != i {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	af = c + bG
	ag = H & 65535
	ah = ag << 3
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cR
	fd = *(*float64)(unsafe.Add(a, uint32(af+ah+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fd
E:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	Fn10157(m, b+1136, b+848, 263368, 3581016)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(a6+-1) {
		goto F
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto h
	}
c:
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = df
	aq = 0
	fi = *(*float64)(unsafe.Add(a, uint32(l1)))
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dg == 7 {
		goto G
	}
	p = aq
H:
	if p == 0 {
		q = aq
		goto I
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bU
I:
	if q == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[52])))
	if int32(uint32(K)>>16) != q {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + bV
	as = K & 65535
	at = as << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dh
	fj = *(*float64)(unsafe.Add(a, uint32(ar+at+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fj
J:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bc
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dl
	Fn10157(m, b+1104, b+688, 45288, 3581304)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = do
	Fn9870(m, b+1072, b+672, b+656, b+640)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dt
	au = 0
	fk = *(*float64)(unsafe.Add(a, uint32(l1)))
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if du == 7 {
		goto K
	}
	r = au
L:
	if r == 0 {
		s = au
		goto M
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bZ
M:
	if s == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[53])))
	if int32(uint32(L)>>16) != s {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + b0
	aw = L & 65535
	ax = aw << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dv
	fl = *(*float64)(unsafe.Add(a, uint32(av+ax+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fl
N:
	U = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	Fn9870(m, b+1056, b+608, b+592, b+576)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = W
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dC
	if 1 < uint64(W+-1) {
		goto O
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto k
	}
e:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dO
	Fn9907(m, b+960, b+512)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dQ
	aC = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dR == 7 {
		goto P
	}
	v = aC
Q:
	if v == 0 {
		w = aC
		goto R
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = b9
R:
	if w == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[54])))
	if int32(uint32(O)>>16) != w {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aD = c + ca
	aE = O & 65535
	aF = aE << 3
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dS
	fp = *(*float64)(unsafe.Add(a, uint32(aD+aF+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fp
S:
	X = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dY
	Fn9870(m, b+1024, b+480, b+464, b+448)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if cd == 0 {
		goto T
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d2
	Fn9166(m, b+1152, b+432, 97168, b+416, 3581664, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d6
	aG = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d7 == 7 {
		goto U
	}
	x = aG
V:
	if x == 0 {
		y = aG
		goto W
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cf
W:
	if y == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[55])))
	if int32(uint32(P)>>16) != y {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aH = c + cg
	aI = P & 65535
	aJ = aI << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d8
	fr = *(*float64)(unsafe.Add(a, uint32(aH+aJ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fr
X:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bg
	ci = 0
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = Fn10113(m, aK+2377, g)
	a = m.M
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bi
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eb
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(cj)
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ed
	Fn9870(m, b+1008, b+384, b+368, b+352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if cl == 0 {
		goto Y
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ej
	Fn9166(m, b+960, b+336, 127032, b+320, 3581880, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = el
	fs = *(*float64)(unsafe.Add(a, uint32(l1)))
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if em == 7 {
		goto Z
	}
	z = 0
aa:
	if z == 0 {
		A = ci
		goto ab
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cn
ab:
	if A == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[56])))
	if int32(uint32(Q)>>16) != A {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aL = c + co
	aM = Q & 65535
	aN = aM << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = en
	ft = *(*float64)(unsafe.Add(a, uint32(aL+aN+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ft
ac:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	bj = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	Fn9870(m, b+960, b+288, b+272, b+256)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = et
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(bl+-1) {
		goto ad
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto o
	}
p:
	aS = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l1)))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eN == 7 {
		goto ae
	}
	D = aS
af:
	if D == 0 {
		E = aS
		goto ag
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cz
ag:
	if E == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[57])))
	if int32(uint32(S)>>16) != E {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aT = c + cA
	aU = S & 65535
	aV = aU << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eO
	fx = *(*float64)(unsafe.Add(a, uint32(aT+aV+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fx
ah:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eS
	Fn9881(m, b+960, b+128, b+112)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eU
ai:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if cD == 0 {
		goto aj
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	Fn9166(m, b+960, b+96, 127056, b+80, 3582240, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e2
	aW = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e3 == 7 {
		goto ak
	}
	F = aW
al:
	if F == 0 {
		G = aW
		goto am
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = cF
am:
	if G == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[58])))
	if int32(uint32(T)>>16) != G {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	aX = c + cG
	aY = T & 65535
	aZ = aY << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e4
	fz = *(*float64)(unsafe.Add(a, uint32(aX+aZ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fz
s:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ac
	bp = 4681570977488830464
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fa
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
t:
	m.G0 = b + 3216
	return
a:
	return
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cP
	goto t
z:
	if a3 == 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cN
	bE = Fn10003(m, b+880)
	a = m.M
	if bE != 0 {
		goto A
	}
	goto d
B:
	h = base.I32_trunc_sat_f64_u(fc)
	goto C
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cT
	Fn9162(m, b+960, b+864, 245536, 3580944)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto E
h:
	ai = 0
	fe = *(*float64)(unsafe.Add(a, uint32(l1)))
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cW == 7 {
		goto an
	}
	j = ai
ao:
	if j == 0 {
		k = ai
		goto ap
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bK
ap:
	if k == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[59])))
	if int32(uint32(I)>>16) != k {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aj = c + bL
	ak = I & 65535
	al = ak << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cX
	ff = *(*float64)(unsafe.Add(a, uint32(aj+al+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ff
aq:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a7
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c1
	Fn9881(m, b+960, b+800, b+784)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if a9 != 1 {
		goto ar
	}
	if base.F64_eq(f, float64(44)) != 0 {
		goto b
	}
	if base.F64_eq(f, float64(61)) != 0 {
		goto b
	}
	if base.F64_eq(f, float64(58)) != 0 {
		goto b
	}
	if base.F64_ne(f, float64(41)) != 0 {
		goto c
	}
b:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c3
	am = 0
	fg = *(*float64)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c4 == 7 {
		goto as
	}
	n = am
at:
	if n == 0 {
		o = am
		goto au
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bQ
au:
	if o == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[60])))
	if int32(uint32(J)>>16) != o {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	an = c + bR
	ao = J & 65535
	ap = ao << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c5
	fh = *(*float64)(unsafe.Add(a, uint32(an+ap+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fh
av:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = db
	Fn9870(m, b+960, b+752, b+736, b+720)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
	goto t
F:
	if a6 == 0 {
		goto c
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cV
	bJ = Fn10003(m, b+832)
	a = m.M
	if bJ == 0 {
		goto c
	}
	goto h
an:
	j = base.I32_trunc_sat_f64_u(fe)
	goto ao
u:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cZ
	Fn9162(m, b+960, b+816, 264792, 3581088)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto aq
ar:
	l = base.I32_trunc_sat_f64_u(f)
	e = base.I32_wrap_i64(a9)
	bO = base.B2i32(e != 1)
	if e != 1 {
		goto aw
	}
	if l == 44 {
		goto b
	}
aw:
	if e != 1 {
		goto ax
	}
	if l == 61 {
		goto b
	}
ax:
	bP = base.B2i32(e != 1)
	if e != 1 {
		goto ay
	}
	if l == 58 {
		goto b
	}
ay:
	if e != 1 {
		goto c
	}
	if l != 41 {
		goto c
	}
	goto b
as:
	n = base.I32_trunc_sat_f64_u(fg)
	goto at
v:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	Fn9162(m, b+960, b+768, 279760, 3581160)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto av
G:
	p = base.I32_trunc_sat_f64_u(fi)
	goto H
i:
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dj
	Fn9162(m, b+960, b+704, 262328, 3581232)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto J
K:
	r = base.I32_trunc_sat_f64_u(fk)
	goto L
j:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dx
	Fn9162(m, b+960, b+624, 308560, 3581376)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto N
k:
	ay = 0
	fm = *(*float64)(unsafe.Add(a, uint32(l1)))
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dF == 7 {
		goto az
	}
	t = ay
aA:
	if t == 0 {
		u = ay
		goto aB
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = b4
aB:
	if u == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[61])))
	if int32(uint32(N)>>16) != u {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	az = c + b5
	aA = N & 65535
	aB = aA << 3
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dG
	fn = *(*float64)(unsafe.Add(a, uint32(az+aB+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fn
aC:
	be = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	Fn10157(m, b+1120, b+528, 263632, 3581520)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dK
	goto e
O:
	if W == 0 {
		goto e
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dE
	b3 = Fn10003(m, b+560)
	a = m.M
	if b3 == 0 {
		goto e
	}
	goto k
az:
	t = base.I32_trunc_sat_f64_u(fm)
	goto aA
w:
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dI
	Fn9162(m, b+960, b+544, 245536, 3581448)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aC
P:
	v = base.I32_trunc_sat_f64_u(fo)
	goto Q
l:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dU
	Fn9162(m, b+960, b+496, 269176, 3581592)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto S
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn10017(m, 42, 96824)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	x = base.I32_trunc_sat_f64_u(fq)
	goto V
m:
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ea
	Fn9162(m, b+960, b+400, 308640, 3581736)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto X
Z:
	z = base.I32_trunc_sat_f64_u(fs)
	goto aa
n:
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ep
	Fn9162(m, b+960, b+304, 268080, 3581952)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ac
o:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ex
	aO = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l1)))
	ey = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ey == 7 {
		goto aD
	}
	B = aO
aE:
	if B == 0 {
		C = aO
		goto aF
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cs
aF:
	if C == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[62])))
	if int32(uint32(R)>>16) != C {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aP = c + ct
	aQ = R & 65535
	aR = aQ << 3
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ez
	fv = *(*float64)(unsafe.Add(a, uint32(aP+aR+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fv
aG:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eD
	cv = Fn10113(m, aK+2378, g)
	a = m.M
	bm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(cv)
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eG
	Fn9876(m, b+960, b+208, b+192, b+176, b+160)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eM
	goto ai
ad:
	if bl == 0 {
		goto p
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ev
	cr = Fn10003(m, b+240)
	a = m.M
	if cr == 0 {
		goto p
	}
	goto o
aD:
	B = base.I32_trunc_sat_f64_u(fu)
	goto aE
x:
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	Fn9162(m, b+960, b+224, 308640, 3582024)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aG
ae:
	D = base.I32_trunc_sat_f64_u(fw)
	goto af
q:
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eQ
	Fn9162(m, b+960, b+144, 279880, 3582168)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ah
ak:
	F = base.I32_trunc_sat_f64_u(fy)
	goto al
r:
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e6
	Fn9162(m, b+960, b+64, 245008, 3582312)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn7046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a8, b, a9, ba, bb, bc, bd, be, bf, e, T, x, U, V, W, X int32
	var r, bg, bh, s, Y, bi, bj, Z, bk, bl, bm, aa, g, ab, A, bn int32
	var bo, bp, ac, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ad int32
	var h, ae, B, bC, bD, bE, af, bF, bG, bH, bI, C, ag, bJ, ah, y int32
	var ai, aj, D, E, ak, v, bK, bL, al, bM, bN, bO, bP, bQ, am, i int32
	var bR, bS, bT, an, bU, bV, bW, bX, ao, ap, bY, bZ, b0, b1, aq, ar int32
	var b2, b3, b4, b5, b6 int32
	var c, b7, b8, F, b9, ca, cb, cc, as, G, cd, ce, j, cf, H, at int64
	var cg, ch, f, ci, cj, ck, cl, cm, k, cn, I, au, co, cp, J, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, av, cM, cN, aw, cO, cP, cQ, ax, cR, cS, cT int64
	var cU, cV, cW, cX, z, l, cY, ay, az, aA, cZ, c0, c1, c2, n, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, aB int64
	var aC, dj, aD, dk, dl, dm, dn, do, dp, aE, dq, dr, ds, dt, o, aF int64
	var K, du, aG, dv, dw, w, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, aH, aI, dK, dL, L, aJ, p, dM, N, aK, dN, dO, O int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aL, aM, P, ef, eg, q int64
	var aN, aO, aP, aQ, aR, eh, ei, aS, aT, ej, ek, el, em, aU, aV, t int64
	var aW, aX, aY, aZ, en, eo int64
	var Q, a0, ep, eq, a1, er, d, es, et, a2, eu, R, a3, a4, ev, a5 float64
	var a6, ew, ex, ey, ez, u, eA, a7, eB, S float64
	_, _ = bg, bh
	a8 = m.G0
	b = a8 - 3744
	m.G0 = b
	if 33030144 <= uint32(b+1680) {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a9-(b+1680)) < 131073 {
		goto q
	}
	Fn8678(m, b+1680)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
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
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b8
	Fn10157(m, b+3728, b+944, 429208, 3684552)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	F = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = Q
	if 1 < uint64(F+-1) {
		goto E
	}
	a0 = float64(0)
	if base.F64_gt(Q, a0)|base.F64_lt(Q, a0) == 1 {
		goto r
	}
s:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if G == 6 {
		goto F
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ce
	Fn9551(m, b+3728, b+912)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	T = base.I32_trunc_sat_f64_u(ep)
	x = e + T
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U < 1 {
		goto G
	}
	V = e + l1
	W = b + 1184
	X = b + 1152
	r = base.I32_wrap_i64(G)
	bg = base.B2i32(r != 72)
	bh = base.B2i32(r&-129 != 67)
	s = bf
	Y = U
H:
	if uint32(Y) <= uint32(s) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bi) <= uint32(s) {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bj+s<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	d = base.F64_reinterpret_i64(j)
	f = 1
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ci
	bl = Fn10129(m, b+880, 214544, 5)
	a = m.M
	if bl != 0 {
		goto J
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ck
	bm = Fn10129(m, b+864, 214584, 4)
	a = m.M
	if bm == 0 {
		goto K
	}
J:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cm
	if r != 72 {
		goto L
	}
	if f != 1 {
		goto f
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	g = base.I32_trunc_sat_f64_u(d)
M:
	if 2147483646 < uint32(g) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto v
	}
	es = *(*float64)(unsafe.Add(a, uint32(l4)))
	ab = base.I32_trunc_sat_f64_u(es)
	A = e + ab
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bn) <= uint32(g) {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bo) <= uint32(g) {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bp+g<<3)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto N
	}
	J = 1
	R = base.F64_reinterpret_i64(k)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = R
g:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	Fn7047(m, b+3728, b+736, b+720)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
K:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cL
	Fn7041(m, b+3728, b+704)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	if 1 < uint64(av+-1) {
		goto O
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto h
	}
d:
	aq = s + 1
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq < ar {
		s = aq
		Y = ar
		goto H
	}
G:
	if G == 0 {
		goto P
	}
	aS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aS
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn9166(m, b+3728, b+304, 429208, b+288, 3684696, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 0 {
		goto Q
	}
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = em
i:
	m.G0 = b + 3744
	return
a:
	return
F:
	aV = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aV
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = t
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aW
	aX = 4691120648292925440
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = t
	aZ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn9118(m, b+1504, b+64, b+48, b+32, b+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = eo
	Fn10015(m, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn10017(m, 42, 96824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bd == 0 {
		goto R
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto i
E:
	if F == 0 {
		goto s
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ca
	bc = Fn10003(m, b+928)
	a = m.M
	if bc == 0 {
		goto s
	}
	goto r
R:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto i
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(T)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cg
	Fn9424(m, b+3728, b+896, s)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	er = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	d = er
	f = ch
	goto t
I:
	if j&4398046511104 == 0 {
		goto S
	}
	Z = b + 3728
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	a1 = eq
	H = cf
T:
	if base.I32_wrap_i64(H) != 0 {
		d = a1
		f = H
		goto t
	}
	goto b
S:
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	H = int64(uint64(j)>>43) & 255
	goto T
f:
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	Fn9878(m, b+3728, b+816, b+800)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cF
	goto g
L:
	if r&-129 != 67 {
		goto f
	}
	if f != 1 {
		goto f
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	Fn9060(m, b+3728, b+848, b+832)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cz
	goto g
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto U
	}
	aa = 0
V:
	g = aa
	goto M
U:
	aa = -1
	goto V
v:
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	Fn9878(m, b+1632, b+784, b+768)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(ab)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	co = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	Fn9424(m, b+3728, b+752, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	J = cp
	R = eu
	goto w
N:
	if k&4398046511104 == 0 {
		goto W
	}
	ac = b + 3728
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	et = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	I = cn
	a2 = et
X:
	if base.I32_wrap_i64(I) != 0 {
		J = I
		R = a2
		goto w
	}
	goto c
W:
	I = int64(uint64(k)>>43) & 255
	a2 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto X
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(l1)
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(V)+128)))
	ev = *(*float64)(unsafe.Add(a, uint32(V)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cQ
	Fn9889(m, b+1392, b+672, b+656)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(ax+-1) {
		goto Y
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) != 1 {
		goto j
	}
Z:
	if r != 72 {
		goto aa
	}
	if f != 1 {
		goto k
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(d)
ab:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	ex = *(*float64)(unsafe.Add(a, uint32(l4)))
	ae = base.I32_trunc_sat_f64_u(ex)
	B = e + ae
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bC) <= uint32(h) {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bD) <= uint32(h) {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bE+h<<3)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = n
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aC
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dj
	if base.I32_wrap_i64(aC) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ae)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aD
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dk
	Fn9424(m, b+3728, b+528, h)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dm
ad:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = do
n:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dp
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 2
	C = base.I32_wrap_i64(aE)
	ag = base.B2i32(2 < uint32(C&-5)) & base.B2i32(C&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(ag)
	if ag == 0 {
		goto d
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dr
	Fn9551(m, b+3728, b+512)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dt
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	ah = base.I32_trunc_sat_f64_u(ey)
	y = e + ah
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai < 1 {
		goto d
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aj = base.I32_trunc_sat_f64_u(ez)
	D = e + aj
	E = e
	ak = ai
	v = 0
ae:
	if uint32(ak) <= uint32(v) {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bK) <= uint32(v) {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = *(*int64)(unsafe.Add(a, uint32(E+bL)))
	if o == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(o) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = o
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = K
	du = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = du
	if base.I32_wrap_i64(K) != 0 {
		w = K
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ah)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dv
	Fn9424(m, b+1616, b+496, v)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	w = dw
ag:
	u = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dx
	bN = Fn10129(m, b+480, 214544, 5)
	a = m.M
	if bN != 0 {
		goto ah
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dz
	bO = Fn10129(m, b+464, 214584, 4)
	a = m.M
	if bO == 0 {
		goto ai
	}
ah:
	if f&4294967167 != 67 {
		goto aj
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dB
ak:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dF
	if w&4294967167 != 67 {
		goto al
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dH
am:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aI
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(X))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(W))) = aI
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = aH
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = L
	Fn10143(m, b+1536, 5, b+1136)
	a = m.M
	if C != 72 {
		goto z
	}
	if w != 1 {
		goto z
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_u(u)
an:
	if 2147483646 < uint32(i) {
		goto B
	}
	if base.F64_ne(u, base.F64_convert_i32_u(i)) != 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bR) <= uint32(i) {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bS) <= uint32(i) {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+bT+i<<3)))
	if p == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(p) {
		goto ao
	}
	S = base.F64_reinterpret_i64(p)
	O = 1
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = S
D:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d2
	Fn7047(m, b+3728, b+336, b+320)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ao = v + 1
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap <= ao {
		goto d
	}
	E = E + 8
	ak = ap
	v = ao
	goto ae
O:
	if av == 0 {
		goto h
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cN
	bw = Fn10003(m, b+688)
	a = m.M
	if bw != 0 {
		goto d
	}
	goto h
j:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if cT&4294967167 != 67 {
		goto ap
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cV
aq:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4691125596095250432
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4691124634022576128
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	ew = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4691123809388855296
	Fn10143(m, b+1616, 5, b+1312)
	a = m.M
	ay = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	aA = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	Fn9118(m, b+1296, b+144, b+128, b+112, b+96)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	Fn10015(m, b+80)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ax == 0 {
		goto j
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cS
	by = Fn10003(m, b+640)
	a = m.M
	if by != 0 {
		goto Z
	}
	goto j
ap:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cX
	Fn9072(m, b+3728, b+160)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto aq
l:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aB
	goto m
k:
	dd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	Fn9878(m, b+3728, b+592, b+576)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = di
	goto n
aa:
	if r&-129 != 67 {
		goto k
	}
	if f != 1 {
		goto k
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = da
	Fn9060(m, b+3728, b+624, b+608)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dc
	goto n
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ar
	}
	ad = 0
as:
	h = ad
	goto ab
ar:
	ad = -1
	goto as
y:
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	Fn9878(m, b+1648, b+560, b+544)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto n
ac:
	if n&4398046511104 != 0 {
		af = b + 3728
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
ai:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if d3&4294967167 != 67 {
		goto at
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d5
au:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if ea&4294967167 != 67 {
		goto av
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ec
aw:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aM
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4691125870973157376
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 4691126970484785152
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = P
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = q
	Fn10143(m, b+3728, 5, b+1040)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aO
	aP = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aP
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = q
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	Fn9118(m, b+1024, b+240, b+224, b+208, b+192)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	Fn10015(m, b+176)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aF
	goto p
af:
	if o&4398046511104 != 0 {
		al = b + 3728
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto p
aj:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dD
	Fn9072(m, b+3728, b+448)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto ak
al:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	Fn9072(m, b+3728, b+432)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto am
z:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dW
	Fn9878(m, b+3728, b+416, b+400)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dY
	goto D
A:
	if base.F64_gt(u, float64(0)) != 0 {
		goto ax
	}
	am = 0
ay:
	i = am
	goto an
ax:
	am = -1
	goto ay
B:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dS
	Fn9878(m, b+1520, b+384, b+368)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto D
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aj)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aK
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dN
	Fn9424(m, b+3728, b+352, i)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	eB = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	S = eB
	O = dO
	goto C
ao:
	if p&4398046511104 == 0 {
		goto az
	}
	an = b + 3728
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	a7 = eA
	N = dM
aA:
	if base.I32_wrap_i64(N) != 0 {
		S = a7
		O = N
		goto C
	}
	goto e
az:
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	N = int64(uint64(p)>>43) & 255
	goto aA
at:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d7
	Fn9072(m, b+3728, b+272)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto au
av:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	Fn9072(m, b+3728, b+256)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto aw
Q:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto i
}
func Fn9342(m *base.Module) int32 {
	b := m.M
	var bJ, a, e, f, bK, bL, d, c, g, h, i, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, j int32
	var k, l, n, o, p, ct, q, r, s, t, cu, cv, u, v, w, x int64
	var cw, cx, y, z, A, B, cy, cz, C, D, E, F, cA, cB, G, H int64
	var I, J, cC, cD, K, L, N, O, cE, cF, P, Q, R, S, cG, cH int64
	var T, U, V, W, cI, cJ, X, Y, Z, aa, cK, cL, ab, ac, ad, ae int64
	var cM, cN, af, ag, ah, ai, cO, cP, aj, ak, al, am, cQ, cR, an, ao int64
	var ap, aq, cS, cT, ar, as, at, au, cU, cV, av, aw, ax, ay, cW, cX int64
	var az, aA, aB, aC, cY, cZ, aD, aE, aF, aG, c0, c1, aH, aI, aJ, aK int64
	var c2, c3, aL, aM, aN, aO, c4, c5, aP, aQ, aR, aS, c6, c7, aT, aU int64
	var aV, aW, c8, c9, aX, aY, aZ, a0, da, db, a1, a2, a3, a4, dc, dd int64
	var a5, a6, a7, a8, de, df, a9, ba, bb, bc, dg, dh, bd, be, bf, bg int64
	var di, dj, bh, bi, bj, bk, dk, dl, bl, bm, bn, bo, dm, dn, bp, bq int64
	var br, bs, do, dp, bt, bu, dq, dr, ds, dt, bv, bw, bx, by, du, dv int64
	var bz, bA, bB, bC, dw, dx, bD, bE, bF, bG, dy, dz, dA, dB, dC, dD int64
	var dE, dF, bH, bI, dG, dH, dI, dJ int64
	_ = cp
	bJ = m.G0
	a = bJ - 2880
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[63]))
	if e != 0 {
		j = e
		goto b
	}
	f = 0
	bK = *(*int32)(unsafe.Add(b, _consts[1]))
	bL = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	d = Fn10049(m, bL, 7)
	b = m.M
	c = bK + d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(f)
	g = d + 16
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, _consts[63])) = d
	bM = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(bM)
	*(*int32)(unsafe.Add(b, uint32(c))) = 3145728
	bN = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(bN)
	k = 4680784826674970624
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = k
	l = 4679346665465839616
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = l
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(d)
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = n
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ct
	Fn9338(m, a+2816, a+1712, a+1696, a+1680, 10)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	q = 4679347215221653504
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = r
	s = 4680794722279620608
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = s
	t = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = t
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cv
	Fn9338(m, a+2816, a+1664, a+1648, a+1632, 10)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	u = 4679347764977467392
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = v
	w = 4680794172523806720
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = w
	x = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = x
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cx
	Fn9338(m, a+2816, a+1616, a+1600, a+1584, 10)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = 4679348314733281280
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = z
	A = 4680796371547062272
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = A
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = B
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cz
	Fn9338(m, a+2816, a+1568, a+1552, a+1536, 10)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	C = 4679349414244909056
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = D
	E = 4680799670081945600
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = F
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cB
	Fn9338(m, a+2816, a+1520, a+1504, a+1488, 10)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	G = 4679350513756536832
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = H
	I = 4680796921302876160
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = I
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = J
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cD
	Fn9338(m, a+2816, a+1472, a+1456, a+1440, 10)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	K = 4679351613268164608
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = L
	N = 4680798570570317824
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = O
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	Fn9338(m, a+2816, a+1424, a+1408, a+1392, 10)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	P = 4679352712779792384
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = Q
	R = 4680791423744737280
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = S
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cH
	Fn9338(m, a+2816, a+1376, a+1360, a+1344, 10)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	T = 4679353812291420160
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = U
	V = 4680793073012178944
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = W
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cJ
	Fn9338(m, a+2816, a+1328, a+1312, a+1296, 10)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	X = 4679354911803047936
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = Y
	Z = 4680790873988923392
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aa
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cL
	Fn9338(m, a+2816, a+1280, a+1264, a+1248, 10)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ab = 4679356011314675712
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ac
	ad = 4680801319349387264
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ae
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cN
	Fn9338(m, a+2816, a+1232, a+1216, a+1200, 10)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	af = 4679356561070489600
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = ag
	ah = 4680785376430784512
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ai
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cP
	Fn9338(m, a+2816, a+1184, a+1168, a+1152, 10)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aj = 4679357660582117376
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ak
	al = 4680795821791248384
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = am
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cR
	Fn9338(m, a+2816, a+1136, a+1120, a+1104, 10)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	an = 4679358760093745152
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ao
	ap = 4680790324233109504
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aq
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cT
	Fn9338(m, a+2816, a+1088, a+1072, a+1056, 10)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ar = 4679359859605372928
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = as
	at = 4680787025698226176
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = au
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cV
	Fn9338(m, a+2816, a+1040, a+1024, a+1008, 10)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	av = 4679360959117000704
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aw
	ax = 4680793622767992832
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ay
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cX
	Fn9338(m, a+2816, a+992, a+976, a+960, 10)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	az = 4679361508872814592
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aA
	aB = 4680786475942412288
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aC
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cZ
	Fn9338(m, a+2816, a+944, a+928, a+912, 10)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aD = 4679362608384442368
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aE
	aF = 4680797471058690048
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aG
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c1
	Fn9338(m, a+2816, a+896, a+880, a+864, 10)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aH = 4679363158140256256
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aI
	aJ = 4680787575454040064
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aK
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c3
	Fn9338(m, a+2816, a+848, a+832, a+816, 10)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aL = 4679363707896070144
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aM
	aN = 4680788125209853952
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aO
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c5
	Fn9338(m, a+2816, a+800, a+784, a+768, 10)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aP = 4679364807407697920
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aQ
	aR = 4680788674965667840
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aS
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c7
	Fn9338(m, a+2816, a+752, a+736, a+720, 10)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aT = 4679366456675139584
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aU
	aV = 4680795272035434496
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aW
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c9
	Fn9338(m, a+2816, a+704, a+688, a+672, 10)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aX = 4679367556186767360
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aY
	aZ = 4680798020814503936
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a0
	da = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = db
	Fn9338(m, a+2816, a+656, a+640, a+624, 10)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a1 = 4679368105942581248
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a2
	a3 = 4680789224721481728
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a4
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dd
	Fn9338(m, a+2816, a+608, a+592, a+576, 10)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a5 = 4679368655698395136
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a6
	a7 = 4680789774477295616
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a8
	de = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = df
	Fn9338(m, a+2816, a+560, a+544, a+528, 10)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a9 = 4676980516442865664
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ba
	bb = 4680791973500551168
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bb
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bc
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dh
	Fn9338(m, a+2816, a+512, a+496, a+480, 10)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bd = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = be
	bf = 4680799120326131712
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bg
	di = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dj
	Fn9338(m, a+2816, a+464, a+448, a+432, 10)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bh = 4679021210024017920
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bi
	bj = 4698060903126401024
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bk
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dl
	Fn9338(m, a+2816, a+416, a+400, a+384, 10)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bl = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = bm
	bn = 4680800219837759488
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bo
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dn
	Fn9338(m, a+2816, a+368, a+352, a+336, 10)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bp = 4679241662105387008
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bq
	br = 4680800769593573376
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bs
	do = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dp
	Fn9338(m, a+2816, a+320, a+304, a+288, 10)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bt = 4680784276919156736
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bt
	bu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dr
	ds = *(*int64)(unsafe.Add(b, _consts[65]))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ds
	dt = *(*int64)(unsafe.Add(b, _consts[66]))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dt
	Fn9338(m, a+2816, a+272, a+256, a+240, 10)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bv = 4678213068977602560
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bv
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bw
	bx = 4680792523256365056
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bx
	by = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	du = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dv
	Fn9338(m, a+2816, a+224, a+208, a+192, 10)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bz = 4679242761617014784
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bz
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bA
	bB = 4680785926186598400
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bB
	bC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dx
	Fn9338(m, a+2816, a+176, a+160, a+144, 10)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	bD = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bE
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bF
	bG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dz
	Fn9338(m, a+2816, a+128, a+112, a+96, 8)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn9345(m, a+1760)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dB
	dC = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dC
	dD = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dF
	Fn9338(m, a+2816, a+80, a+64, a+48, 2)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = 4635329916471083008
	co = *(*int32)(unsafe.Add(b, _consts[69]))
	if co != 0 {
		goto e
	}
	cp = Fn9340(m)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
e:
	bH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bH
	bI = 4680766134977298432
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bI
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a))) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bH
	Fn9338(m, a+2816, a+32, a+16, a, 10)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(b, _consts[63]))
	j = cs
b:
	m.G0 = a + 2880
	return j
c:
	i = g
	goto d
a:
	return 0
}
